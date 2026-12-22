package io.github.voobrazimoe.pinballfantasies;

import android.app.Activity;
import android.content.Intent;
import android.database.Cursor;
import android.net.Uri;
import android.provider.DocumentsContract;
import android.util.Log;
import android.widget.Button;
import android.widget.FrameLayout;
import android.widget.Toast;
import java.io.*;
import java.nio.charset.StandardCharsets;
import java.util.*;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import android.os.Build;
import android.os.Bundle;
import android.view.WindowManager;

import androidx.core.view.WindowCompat;
import androidx.core.view.WindowInsetsCompat;
import androidx.core.view.WindowInsetsControllerCompat;

import com.google.androidgamesdk.GameActivity;

public final class PinballActivity extends GameActivity {
    static {
        System.loadLibrary("c++_shared");
        System.loadLibrary("pinball_android");
    }

    private static final int IMPORT_TREE = 2;
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private DataImport importer, demo;
    private long session;
    private Button importButton;
    private FirstRunShell firstRun;
    private boolean importBusy = true, keyboardPresent;
    private volatile boolean closed;
    private boolean resumed, focused;
    private Controls controls;
    private ControlMenu menu;
    private ControlOverlay overlay;
    private HardwareKeyboard keyboard;
    private AndroidGamepad gamepad;
    private boolean gamepadEngineReady, gamepadUsed, revealing;
    private android.hardware.SensorManager sensors;
    private android.hardware.Sensor accelerometer;
    private final ShakeDetector shakeDetector=new ShakeDetector();
    private boolean shakeListening;
    private final android.hardware.SensorEventListener shakeListener=new android.hardware.SensorEventListener() {
        @Override public void onSensorChanged(android.hardware.SensorEvent e) {
            if (controls!=null && shakeDetector.sample(e.values[0],e.values[1],e.values[2],e.timestamp)
                    && controls.shake() && overlay!=null)
                // A short tick confirms each shake nudge; taps and keys stay silent as before.
                overlay.performHapticFeedback(android.view.HapticFeedbackConstants.KEYBOARD_TAP,
                        android.view.HapticFeedbackConstants.FLAG_IGNORE_VIEW_SETTING);
        }
        @Override public void onAccuracyChanged(android.hardware.Sensor sensor,int accuracy) {}
    };
    private final int[] viewport=new int[8];
    static native void nativeViewport(int[] bounds);
    private final android.os.Handler uiHandler=new android.os.Handler(android.os.Looper.getMainLooper());
    private final Runnable refreshUi=new Runnable() {
        public void run() {
            if (closed) return;
            updateImportUi();
            nativeViewport(viewport);
            overlay.viewport(viewport);
            menu.viewport(viewport);
            long state=nativeState(session);
            menu.snapshot(state<0 ? -1 : (int)(state&255),
                    state<0 ? 0 : (int)((state>>8)&255), state<0 ? 0 : (int)((state>>16)&255));
            SettingsStore.syncSide(menu.settings,menu.state,overlay.getWidth()>overlay.getHeight());
            uiHandler.postDelayed(this,100);
        }
    };
    static native long nativeState(long session);
    static native void nativeDetach(long session);
    private boolean diagnostics;
    private AndroidAudio audio;
    static native boolean nativeHasEngine(long session);
    static native void nativeAudio(long session, boolean granted, boolean route);
    private void syncAudio() {
        if (audio != null) audio.eligible(!closed && resumed && focused && nativeHasEngine(session));
    }
    static native void nativeDiagnostics(boolean enabled);
    private void diagnostic(String message) {
        if (diagnostics) Log.i("PinballFantasies", message);
    }
    static native void nativeActive(long session, boolean resumed, boolean focused);
    static native void nativeInput(long session, int kind, int a, int b);
    static native long nativeOpen();
    static native void nativeClose(long session);
    /** The folder with the game files in chosen, unpacked below temp, or null. */
    static native String nativeFindOriginal(byte[] chosen, byte[] temp);
    static native String nativeEngine(long session, int operation, byte[] data, byte[] state);

    private void engineCall(int operation, File data, File state) throws IOException {
        String failure = nativeEngine(session, operation,
                data == null ? null : data.getAbsolutePath().getBytes(StandardCharsets.UTF_8),
                state == null ? null : state.getAbsolutePath().getBytes(StandardCharsets.UTF_8));
        if (failure != null) throw new IOException(failure);
        if (operation != 0) runOnUiThread(() -> {gamepadEngineReady=false;updateImportUi();});
        if (operation == 2) runOnUiThread(() -> { if (!closed) audio.eligible(false); });
    }
    private void updateImportUi() {
        if (firstRun == null) return;
        boolean loaded = nativeHasEngine(session);
        if(loaded && !gamepadEngineReady && gamepad!=null) gamepad.synchronize();
        gamepadEngineReady=loaded;
        firstRun.present(loaded, importBusy, keyboardPresent || gamepadUsed, menu, overlay);
        controls.enabled = resumed && focused && loaded;
    }
    private void status(String event, String message) {
        diagnostic(event + " " + message);
        runOnUiThread(() -> {
            if (!closed) {
                importBusy = false;
                if (firstRun != null) firstRun.startingDemo = false;
                syncAudio();
                updateImportUi();
                if (event.endsWith("REJECTED"))
                    Toast.makeText(this, ImportMessages.failure(message), Toast.LENGTH_LONG).show();
                else if (event.equals("A2_IMPORT_CANCELLED"))
                    Toast.makeText(this, "Import cancelled", Toast.LENGTH_SHORT).show();
            }
        });
    }
    private DataImport.Source assetSource(String directory) throws IOException {
        String[] names = getAssets().list(directory);
        if (names == null || names.length == 0) return null;
        return new DataImport.Source() {
            public Map<String, String> entries() {
                Map<String, String> entries = new LinkedHashMap<>();
                for (String name : names) entries.put(name, directory + "/" + name);
                return entries;
            }
            public InputStream open(String id) throws IOException { return getAssets().open(id); }
        };
    }
    /** The bundled demo runs from its own private copy, never as the imported game,
        so the choice returns on the next launch until the full game is imported. */
    private void requestDemo() {
        if (!importButton.isEnabled()) return;
        importBusy = true;
        firstRun.startingDemo = true;
        updateImportUi();
        diagnostic("A2_DEMO_REQUESTED");
        worker.execute(() -> {
            try {
                demo.recover();
                demo.bootstrap(assetSource("demo"));
                status("A2_DEMO_READY", "Bundled demo ready");
            } catch (IOException | RuntimeException failure) {
                status("A2_DEMO_REJECTED", failure.toString());
            }
        });
    }
    private void requestImport() {
        if (!importButton.isEnabled()) return;
        importBusy = true;
        updateImportUi();
        diagnostic("A2_IMPORT_REQUESTED");
        Intent intent = new Intent(Intent.ACTION_OPEN_DOCUMENT_TREE);
        intent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
        try { startActivityForResult(intent, IMPORT_TREE); }
        catch (RuntimeException failure) { status("A2_IMPORT_REJECTED", failure.toString()); }
    }
    @Override
    protected void onActivityResult(int request, int result, Intent intent) {
        super.onActivityResult(request, result, intent);
        if (request != IMPORT_TREE) return;
        if (result != Activity.RESULT_OK || intent == null || intent.getData() == null) {
            status("A2_IMPORT_CANCELLED", "Import cancelled");
            return;
        }
        Uri tree = intent.getData();
        worker.execute(() -> {
            try {
                importer.install(new DataImport.Source() {
                    public Map<String, String> entries() throws IOException {
                        Uri children = DocumentsContract.buildChildDocumentsUriUsingTree(tree,
                                DocumentsContract.getTreeDocumentId(tree));
                        Map<String, String> entries = new LinkedHashMap<>();
                        String[] projection = {DocumentsContract.Document.COLUMN_DOCUMENT_ID,
                                DocumentsContract.Document.COLUMN_DISPLAY_NAME,
                                DocumentsContract.Document.COLUMN_MIME_TYPE};
                        try (Cursor cursor = getContentResolver().query(children, projection, null, null, null)) {
                            if (cursor == null) throw new IOException("Provider cannot list selected folder");
                            while (cursor.moveToNext()) {
                                String name = cursor.getString(1);
                                if (name == null ||
                                        DocumentsContract.Document.MIME_TYPE_DIR.equals(cursor.getString(2))) continue;
                                if (entries.put(name, cursor.getString(0)) != null)
                                    throw new IOException("Ambiguous filename: " + name);
                            }
                        }
                        return entries;
                    }
                    public InputStream open(String id) throws IOException {
                        return getContentResolver().openInputStream(
                                DocumentsContract.buildDocumentUriUsingTree(tree, id));
                    }
                }, new File(getCacheDir(), "original"), (chosen, temp) -> nativeFindOriginal(
                        chosen.getPath().getBytes(java.nio.charset.StandardCharsets.UTF_8),
                        temp.getPath().getBytes(java.nio.charset.StandardCharsets.UTF_8)));
                status("A2_IMPORT_FINISHED", "Validated Data adopted; real engine ready");
            } catch (IOException | RuntimeException failure) {
                status("A2_IMPORT_REJECTED", failure.toString());
            }
        });
    }
    @Override
    protected void onDestroy() {
        if (gamepad != null) gamepad.close();
        if (keyboard != null) keyboard.close();
        if (audio != null) audio.close();
        closed = true;
        worker.shutdownNow();
        uiHandler.removeCallbacks(refreshUi);
        if (isChangingConfigurations()) nativeDetach(session); else nativeClose(session);
        super.onDestroy();
    }

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        diagnostics = getIntent().getBooleanExtra("PF_DIAGNOSTICS", false)
                || "1".equals(System.getenv("PF_DIAGNOSTICS"));
        nativeDiagnostics(diagnostics);
        super.onCreate(savedInstanceState);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            WindowManager.LayoutParams attributes = getWindow().getAttributes();
            attributes.layoutInDisplayCutoutMode =
                    WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES;
            getWindow().setAttributes(attributes);
        }
        applyImmersiveMode();
        session = nativeOpen();
        audio = new AndroidAudio(this, (enabled, route) -> nativeAudio(session, enabled, route), this::diagnostic);
        android.os.Handler inputHandler = new android.os.Handler(getMainLooper());
        controls = new Controls((kind,a,b) -> nativeInput(session,kind,a,b),
                (milliseconds,release) -> inputHandler.postDelayed(release,milliseconds));
        gamepad = new AndroidGamepad(this,(kind,a,b) -> nativeInput(session,kind,a,b),this::gamepadUsed);
        getOnBackPressedDispatcher().addCallback(this,new androidx.activity.OnBackPressedCallback(true) {
            @Override public void handleOnBackPressed() { if (!menu.dismiss()) controls.tap(1); }
        });
        FrameLayout interaction = new FrameLayout(this);
        overlay = new ControlOverlay(this,controls);
        interaction.addView(overlay,new FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT,FrameLayout.LayoutParams.MATCH_PARENT));
        menu = new ControlMenu(this,controls);
        interaction.addView(menu,new FrameLayout.LayoutParams(FrameLayout.LayoutParams.MATCH_PARENT,
                FrameLayout.LayoutParams.MATCH_PARENT));
        overlay.state=menu.state;
        sensors=(android.hardware.SensorManager)getSystemService(SENSOR_SERVICE);
        accelerometer=sensors==null ? null : sensors.getDefaultSensor(android.hardware.Sensor.TYPE_ACCELEROMETER);
        menu.shake=getPreferences(MODE_PRIVATE).getBoolean("shake_nudge",true);
        menu.shakeChanged=()->{
            getPreferences(MODE_PRIVATE).edit().putBoolean("shake_nudge",menu.shake).apply();
            syncShake();
        };
        SettingsStore.attach(getPreferences(MODE_PRIVATE),controls,menu,overlay);
        controls.gameplay=false;
        keyboard=new HardwareKeyboard(this,present->{
            menu.keyboardMode(present);
            keyboardPresent = present;
            updateImportUi();
        });
        uiHandler.post(refreshUi);
        // Keep framebuffer edge-to-edge. Only interactive UI uses these insets.
        final androidx.core.graphics.Insets[] safe = {androidx.core.graphics.Insets.NONE};
        Runnable geometry = () -> overlay.safeArea(safe[0].left,safe[0].top,
                safe[0].right,safe[0].bottom);
        interaction.addOnLayoutChangeListener((v,l,t,r,b,ol,ot,or,ob)->geometry.run());
        androidx.core.view.ViewCompat.setOnApplyWindowInsetsListener(interaction,(v,insets)->{
            safe[0]=ControlMenu.interactiveInsets(insets);
            menu.safeInsets(safe[0].left,safe[0].top,safe[0].right,safe[0].bottom);
            if (firstRun!=null) firstRun.setPadding(safe[0].left,safe[0].top,
                    safe[0].right,safe[0].bottom);
            geometry.run(); return insets;
        });
        addContentView(interaction,new FrameLayout.LayoutParams(FrameLayout.LayoutParams.MATCH_PARENT,
                FrameLayout.LayoutParams.MATCH_PARENT));
        androidx.core.view.ViewCompat.requestApplyInsets(interaction);
        importer = new DataImport(getNoBackupFilesDir(), new File(getFilesDir(), "State"),
                new DataImport.Engine() {
                    public void validate(File data, File state) throws IOException { engineCall(0, data, state); }
                    public void adopted() { diagnostic("A2_DATA_ADOPTED"); }
                    public void stop() throws IOException { engineCall(2, null, null); }
                    public void bootstrap(File data, File state) throws IOException { engineCall(1, data, state); }
                });
        demo = new DataImport(new File(getNoBackupFilesDir(), "Demo"), new File(getFilesDir(), "State"),
                new DataImport.Engine() {
                    public void validate(File data, File state) throws IOException { engineCall(0, data, state); }
                    public void stop() throws IOException { engineCall(2, null, null); }
                    public void bootstrap(File data, File state) throws IOException { engineCall(1, data, state); }
                });
        boolean hasDemo;
        try { String[] names = getAssets().list("demo"); hasDemo = names != null && names.length > 0; }
        catch (IOException failure) { hasDemo = false; }
        firstRun = new FirstRunShell(this, this::requestImport, hasDemo ? this::requestDemo : null);
        importButton = firstRun.button;
        interaction.addView(firstRun,new FrameLayout.LayoutParams(-1,-1));
        updateImportUi();
        androidx.core.view.ViewCompat.requestApplyInsets(interaction);
        worker.execute(() -> {
            try {
                importer.recover();
                importer.bootstrap(assetSource("personal-data"));
                status(importer.data().exists() ? "A2_DATA_READY" : "A2_SHELL_NO_DATA",
                        importer.data().exists() ? "Real engine ready" : "Select your original game folder to import");
            } catch (IOException | RuntimeException failure) {
                status("A2_BOOTSTRAP_REJECTED", failure.toString());
            }
        });
    }

    @Override
    protected void onResume() {
        super.onResume();
        applyImmersiveMode();
        resumed = true; syncInputs();
    }

    @Override
    public void onWindowFocusChanged(boolean hasFocus) {
        super.onWindowFocusChanged(hasFocus);
        focused = hasFocus; syncInputs();
        if (hasFocus) {
            applyImmersiveMode();
        }
    }

    private void syncInputs() {
        if (controls==null) return;
        // Suspend under the native mutex before clearing Java ownership. Pending
        // spring/mouse edges are discarded by the engine, not fired on focus loss.
        nativeActive(session,resumed,focused);
        syncAudio();
        controls.enabled=resumed && focused && nativeHasEngine(session);
        if (!controls.enabled) controls.clear();
        syncShake();
    }
    // The accelerometer runs only while the game can take input and the player wants shake nudges.
    private void syncShake() {
        boolean want=accelerometer!=null && menu!=null && menu.shake && resumed && focused;
        if (want==shakeListening) return;
        shakeListening=want;
        if (want) {
            shakeDetector.reset();
            sensors.registerListener(shakeListener,accelerometer,android.hardware.SensorManager.SENSOR_DELAY_GAME);
        } else sensors.unregisterListener(shakeListener);
    }
    @Override protected void onPause() {
        resumed=false; syncInputs(); super.onPause();
    }
    @Override public void onConfigurationChanged(android.content.res.Configuration configuration) {
        super.onConfigurationChanged(configuration);
        if(keyboard!=null) keyboard.refresh();
        if(gamepad!=null) gamepad.refresh();
    }
    @Override public boolean dispatchKeyEvent(android.view.KeyEvent event) {
        if (gamepad!=null && gamepad.key(event)) return true;
        // Consume only the make that dismisses our transient UI. Its matching
        // up has no Controls owner, so it cannot leak an Escape into the engine.
        if (menu!=null && event.getKeyCode()==android.view.KeyEvent.KEYCODE_BACK &&
                event.getAction()==android.view.KeyEvent.ACTION_DOWN && menu.dismiss()) return true;
        if (controls!=null && (event.getAction()==android.view.KeyEvent.ACTION_DOWN ||
                event.getAction()==android.view.KeyEvent.ACTION_UP) &&
                controls.key(event.getKeyCode(),event.getAction()==android.view.KeyEvent.ACTION_DOWN,
                             event.getRepeatCount())) return true;
        return super.dispatchKeyEvent(event);
    }
    // Touch controls step aside while a gamepad is in use, like with a hardware keyboard,
    // and come back on disconnect or on the next touch. Last input wins.
    private void gamepadUsed(boolean used) {
        if (used==gamepadUsed) return;
        gamepadUsed=used;
        if (used && controls!=null) controls.cancel();
        if (used && menu!=null) menu.dismiss();
        updateImportUi();
    }
    @Override public boolean dispatchTouchEvent(android.view.MotionEvent event) {
        int action=event.getActionMasked();
        if (action==android.view.MotionEvent.ACTION_DOWN && gamepadUsed) {
            // The touch that brings the controls back only reveals them: no flip or nudge.
            revealing=overlay!=null && !keyboardPresent && nativeHasEngine(session);
            gamepadUsed=false; updateImportUi();
        }
        if (revealing) {
            if (action==android.view.MotionEvent.ACTION_UP || action==android.view.MotionEvent.ACTION_CANCEL)
                revealing=false;
            return true;
        }
        return super.dispatchTouchEvent(event);
    }
    @Override public boolean dispatchGenericMotionEvent(android.view.MotionEvent event) {
        if (gamepad!=null && gamepad.motion(event)) return true;
        return super.dispatchGenericMotionEvent(event);
    }
    @Override public void onBackPressed() {
        if (controls!=null && !menu.dismiss()) controls.tap(1);
    }

    private void applyImmersiveMode() {
        WindowCompat.setDecorFitsSystemWindows(getWindow(), false);
        WindowInsetsControllerCompat controller =
                WindowCompat.getInsetsController(getWindow(), getWindow().getDecorView());
        controller.setSystemBarsBehavior(
                WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE);
        controller.hide(WindowInsetsCompat.Type.systemBars());
    }
}
