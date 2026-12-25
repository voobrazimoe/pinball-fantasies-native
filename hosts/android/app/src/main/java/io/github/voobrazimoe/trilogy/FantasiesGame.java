package io.github.voobrazimoe.trilogy;

final class FantasiesGame extends Game {
    static final String[] TABLES={"Party Land","Speed Devils","Billion Dollar Gameshow","Stones 'N Bones"};
    static final String[] CARDS={"Party Land","Speed Devils","Billion Dollar Gameshow","Stones 'N Bones","Options"};
    private final boolean demo;
    FantasiesGame(boolean demo) { this.demo=demo; }
    @Override String[] title() { return new String[]{"Pinball","Fantasies"}; }
    @Override String logTag() { return "PinballFantasies"; }
    @Override String tableName(int table) { return table>=1 && table<=4 ? TABLES[table-1] : null; }
    /** Muted, desaturated tones from each table's theme, clearly lighter than black; black outside a table. */
    @Override int sideColour(int table) {
        switch(table) {
            case 1: return 0xff3c3352; // Party Land: dusk violet
            case 2: return 0xff523232; // Speed Devils: brick red
            case 3: return 0xff2e3c56; // Billion Dollar Gameshow: studio blue
            case 4: return 0xff3a503c; // Stones 'N Bones: moss
            default: return 0xff000000;
        }
    }
    @Override String[] cards(int table) { return CARDS.clone(); }
    @Override String importHelp() {
        return demo ? "Import the full game from the folder with your original DOS files or the GOG installer, or play the official 10-minute Party Land demo."
                : "Select the folder with your original DOS game files or the GOG installer.";
    }
    @Override String secondAction() { return demo ? "Play 10-minute demo" : null; }
    @Override String secondBusy() { return "Starting demo…"; }
}
