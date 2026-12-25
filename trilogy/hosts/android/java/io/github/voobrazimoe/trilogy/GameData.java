package io.github.voobrazimoe.trilogy;

import android.net.Uri;
import java.io.IOException;

/**
 * A game's way from what the player picked to a running engine. The host
 * calls it on its worker thread, except for secondPicks.
 */
interface GameData {
    /** Starts an earlier import, if there is one. True when the engine runs. */
    boolean start() throws IOException;
    /** Imports from a folder the player picked and starts the engine. */
    void folder(Uri tree) throws IOException;
    /** The second button picks a file, which file() then imports. */
    default boolean secondPicksFile() { return false; }
    /** Imports from a single file the player picked and starts the engine. */
    default void file(Uri document) throws IOException { throw new IOException("Not supported"); }
    /** The second button's own work, when it picks no file. */
    default void second() throws IOException {}
    /** What to tell the player about a failed import. */
    String failure(String detail);
}
