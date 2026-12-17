package io.github.voobrazimoe.pinballfantasies;

/** Player-tuned touch and sound settings. Framework-free, so the policy is testable without Android. */
final class TouchSettings {
    static final int SMALL=0, MEDIUM=1, LARGE=2;
    static final String[] SIZES={"Small","Medium","Large"};
    static final int OPACITY_STEP=25, VOLUME_STEP=10, UNITY_GAIN=65536;
    int zoneSize=MEDIUM;
    /** Zone overlay strength in percent; 50 is the original look, 0 hides the art but keeps the zones. */
    int opacity=50;
    int volume=100;
    /** Landscape only: a muted per-table colour in the side letterboxes instead of black. */
    boolean sideFill;

    static float scale(int size) { return size==SMALL ? .75f : size==LARGE ? 1.25f : 1f; }
    float zoneScale() { return scale(zoneSize); }
    void zoneSize(int size) { zoneSize=Math.max(SMALL,Math.min(LARGE,size)); }
    void opacity(int steps) { opacity=Math.max(0,Math.min(100,opacity+steps*OPACITY_STEP)); }
    void volume(int steps) { volume=Math.max(0,Math.min(100,volume+steps*VOLUME_STEP)); }
    /** Scales an overlay alpha drawn at the default strength. */
    int alpha(int base) { return Math.min(255,Math.round(base*opacity/50f)); }
    /** Q16 output gain. Squared, so each step sounds about as large as the last. */
    int gain() { return Math.round(volume*volume*(UNITY_GAIN/10000f)); }
    /** Muted, desaturated tones from each table's theme, clearly lighter than black; black outside a table. */
    static int sideColour(int table) {
        switch(table) {
            case 1: return 0xff3c3352; // Party Land: dusk violet
            case 2: return 0xff523232; // Speed Devils: brick red
            case 3: return 0xff2e3c56; // Billion Dollar Gameshow: studio blue
            case 4: return 0xff3a503c; // Stones 'N Bones: moss
            default: return 0xff000000;
        }
    }
    /** The renderer's clear colour: the table's side colour in landscape table modes when enabled, else black. */
    int clearColour(SemanticUi state,boolean landscape) {
        if (!sideFill || !landscape || state==null || state.table<1 || state.table>4) return 0xff000000;
        switch(state.mode) {
            case SemanticUi.ATTRACT: case SemanticUi.PLAYING: case SemanticUi.PAUSED: case SemanticUi.QUESTION:
            case SemanticUi.GAME_END: case SemanticUi.INITIALS: case SemanticUi.ENTRY_WAIT: return sideColour(state.table);
            default: return 0xff000000;
        }
    }
    /** Puts stored values back on the step grid and inside the ranges. */
    void sanitize() {
        zoneSize(zoneSize);
        opacity=Math.max(0,Math.min(100,opacity))/OPACITY_STEP*OPACITY_STEP;
        volume=Math.max(0,Math.min(100,volume))/VOLUME_STEP*VOLUME_STEP;
    }
}
