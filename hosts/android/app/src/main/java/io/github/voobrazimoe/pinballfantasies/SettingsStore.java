package io.github.voobrazimoe.pinballfantasies;

import android.content.SharedPreferences;

/** Keeps TouchSettings in the Activity's preferences and applies them to controls, overlay and audio. */
final class SettingsStore {
    private SettingsStore() {}
    /** Master output gain (Q16) applied in the audio callback, after the engine's own mix. */
    static native void nativeVolume(int gain);
    /** Letterbox colour the GL renderer clears to (RGB). */
    static native void nativeSideColour(int rgb);
    private static int lastSide=-1;
    /** Called from the UI refresh: follows mode, table, orientation and the setting. */
    static void syncSide(TouchSettings settings,SemanticUi state,boolean landscape) {
        int colour=settings.clearColour(state,landscape)&0xffffff;
        if (colour==lastSide) return;
        lastSide=colour; nativeSideColour(colour);
    }

    static void attach(SharedPreferences preferences, Controls controls, ControlMenu menu, ControlOverlay overlay) {
        TouchSettings settings=menu.settings;
        settings.zoneSize=preferences.getInt("touch_zone_size",TouchSettings.MEDIUM);
        settings.opacity=preferences.getInt("touch_opacity",50);
        settings.volume=preferences.getInt("master_volume",100);
        settings.sideFill=preferences.getBoolean("side_fill",false);
        settings.sanitize();
        overlay.settings=settings;
        Runnable apply=()->{
            controls.zoneScale=settings.zoneScale();
            nativeVolume(settings.gain());
            overlay.refresh();
        };
        apply.run();
        menu.settingsChanged=()->{
            preferences.edit().putInt("touch_zone_size",settings.zoneSize).putInt("touch_opacity",settings.opacity)
                    .putInt("master_volume",settings.volume).putBoolean("side_fill",settings.sideFill).apply();
            apply.run();
        };
    }
}
