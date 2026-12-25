package io.github.voobrazimoe.trilogy;

import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.LinkOption;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/**
 * Finds the part of a picked folder that can be the game, so that a pick such
 * as Downloads does not copy everything in it. No Android classes.
 */
final class PickedGame {
    interface Visitor { void entry(String id,String name,boolean folder); }
    interface Source {
        void list(String id,Visitor visitor) throws IOException;
        InputStream open(String id) throws IOException;
    }
    /** Imports a private copy and returns the imported game. */
    interface Importer { File run(File copy) throws IOException; }
    /** How a game's files are named, all in lower case. */
    static final class Names {
        /** The DOS game's programs: one of them marks its folder. */
        final List<String> programs;
        /** Folders that belong to the game. The first one marks an installed copy, as a CD image does. */
        final List<String> folders;
        /** A word in the name of the game's own installer. */
        final String installer;
        Names(List<String> programs,List<String> folders,String installer) {
            this.programs=programs; this.folders=folders; this.installer=installer;
        }
    }
    private static final int DEPTH=3;
    private final Names names;
    private final Source source;
    private final File scratch;
    private final Importer importer;
    PickedGame(Names names,Source source,File scratch,Importer importer) {
        this.names=names; this.source=source; this.scratch=scratch; this.importer=importer;
    }
    private static final class Item {
        final String id, name, lower;
        final boolean folder;
        Item(String id,String name,boolean folder) {
            this.id=id; this.name=name; this.folder=folder; lower=name.toLowerCase(Locale.ROOT);
        }
        boolean image() { return !folder && (lower.endsWith(".gog") || lower.endsWith(".iso") || lower.endsWith(".bin") || lower.endsWith(".img")); }
        boolean program() { return !folder && lower.endsWith(".exe"); }
    }
    File folder(String id) throws IOException {
        IOException[] reason={null};
        File found=find(id,DEPTH,reason);
        if (found!=null) return found;
        throw reason[0]!=null ? reason[0] : new IOException("The game is not in the selected folder");
    }
    private File find(String id,int depth,IOException[] reason) throws IOException {
        List<Item> items=list(id), wanted=new ArrayList<>(), programs=new ArrayList<>();
        boolean dos=false, installed=false;
        for (Item item:items) {
            if (!item.folder && names.programs.contains(item.lower)) dos=true;
            if (item.image() || (item.folder && item.lower.equals(names.folders.get(0)))) installed=true;
        }
        if (dos) for (Item item:items) { if (!item.folder || names.folders.contains(item.lower)) wanted.add(item); }
        else if (installed) for (Item item:items) if (item.image() || (item.folder && names.folders.contains(item.lower))) wanted.add(item);
        if (!wanted.isEmpty()) {
            File found=attempt(wanted,reason);
            if (found!=null) return found;
        }
        // Installers one at a time, the likely ones first.
        for (Item item:items) if (item.program() && item.lower.contains(names.installer)) programs.add(item);
        for (Item item:items) if (item.program() && !item.lower.contains(names.installer) && item.lower.contains("setup")) programs.add(item);
        if (!dos) for (Item item:programs) {
            File found=attempt(List.of(item),reason);
            if (found!=null) return found;
        }
        if (depth>0) for (Item item:items) if (item.folder && !item.lower.startsWith(".")) {
            File found=find(item.id,depth-1,reason);
            if (found!=null) return found;
        }
        return null;
    }
    private List<Item> list(String id) throws IOException {
        List<Item> items=new ArrayList<>();
        source.list(id,(child,name,folder)->{ if (safe(name)) items.add(new Item(child,name,folder)); });
        return items;
    }
    private static boolean safe(String name) {
        return !name.isEmpty() && !name.equals(".") && !name.equals("..") && name.indexOf('/')<0 && name.indexOf('\0')<0;
    }
    private File attempt(List<Item> items,IOException[] reason) throws IOException {
        remove(scratch);
        try {
            copy(items,scratch,DEPTH);
            return importer.run(items.size()==1 && !items.get(0).folder ? new File(scratch,items.get(0).name) : scratch);
        } catch (IOException failure) {
            // Another part of the pick may still be the game; a full disk is final.
            if (diskFull(failure.toString())) throw failure;
            if (reason[0]==null) reason[0]=failure;
            return null;
        } finally { remove(scratch); }
    }
    private void copy(List<Item> items,File target,int depth) throws IOException {
        Files.createDirectories(target.toPath());
        for (Item item:items) {
            File out=new File(target,item.name);
            if (item.folder) { if (depth>0) copy(list(item.id),out,depth-1); continue; }
            try (InputStream input=source.open(item.id)) {
                if (input==null) throw new IOException("Unreadable file: "+item.name);
                Files.copy(input,out.toPath());
            }
        }
    }
    /** Imports one picked file: an installer or a CD image. */
    static File file(InputStream input,String name,File scratch,Importer importer) throws IOException {
        if (input==null) throw new IOException("Unreadable file");
        remove(scratch);
        try {
            Files.createDirectories(scratch.toPath());
            File copy=new File(scratch,name!=null && safe(name) ? name : "setup.exe");
            Files.copy(input,copy.toPath());
            return importer.run(copy);
        } finally { remove(scratch); }
    }
    static boolean diskFull(String detail) {
        return detail.contains("ENOSPC") || detail.toLowerCase(Locale.ROOT).contains("no space left");
    }
    static void remove(File file) throws IOException {
        if (!Files.exists(file.toPath(),LinkOption.NOFOLLOW_LINKS)) return;
        if (Files.isDirectory(file.toPath(),LinkOption.NOFOLLOW_LINKS)) {
            File[] children=file.listFiles();
            if (children==null) throw new IOException("Cannot clean private storage");
            for (File child:children) remove(child);
        }
        Files.delete(file.toPath());
    }
}
