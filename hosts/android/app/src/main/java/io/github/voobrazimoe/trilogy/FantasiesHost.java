package io.github.voobrazimoe.trilogy;

import java.io.IOException;

public class FantasiesHost extends HostActivity {
    @Override Game game() { return new FantasiesGame(hasDemo()); }
    @Override GameData data() { return new FantasiesData(this); }
    /** The public APK carries the official 10-minute demo. */
    private boolean hasDemo() {
        try { String[] names=getAssets().list("demo"); return names!=null && names.length>0; }
        catch (IOException failure) { return false; }
    }
}
