package io.github.voobrazimoe.trilogy;

/**
 * What the shared Android host needs to know about one game of the trilogy.
 * Each game's app supplies its own; the engine's modes and keys are shared.
 */
abstract class Game {
    /** The two lines of the first screen's title. */
    abstract String[] title();
    /** Tag of the diagnostic log, the same as the native side's PF_LOG_TAG. */
    abstract String logTag();
    /** The table's name as the engine numbers it, or null outside a table. */
    abstract String tableName(int table);
    /** Muted colour for the side letterboxes of a table; black outside one. */
    abstract int sideColour(int table);
    /** Cards of the table selector; table tells games in several editions apart. */
    abstract String[] cards(int table);
    /** DOS make code of card number index. */
    int cardCode(int index) { return 59+index; }
    /** The key shown on card number index. */
    String cardHint(int index) { return "F"+(index+1); }
    /** What the first screen says about the files to choose. */
    abstract String importHelp();
    /** Label of the first screen's second button, or null for none. */
    String secondAction() { return null; }
    /** The second button while its work runs. */
    String secondBusy() { return secondAction(); }
}
