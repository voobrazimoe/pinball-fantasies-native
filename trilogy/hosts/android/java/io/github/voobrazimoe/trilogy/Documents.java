package io.github.voobrazimoe.trilogy;

import android.content.ContentResolver;
import android.database.Cursor;
import android.net.Uri;
import android.provider.DocumentsContract;
import java.io.IOException;
import java.io.InputStream;
import java.util.ArrayList;
import java.util.List;

/** Reads folders and files the player picked in the system's file picker. */
final class Documents {
    static final class Entry {
        final String id, name;
        final boolean folder;
        Entry(String id,String name,boolean folder) { this.id=id; this.name=name; this.folder=folder; }
    }
    private final ContentResolver resolver;
    private final Uri tree;
    Documents(ContentResolver resolver,Uri tree) { this.resolver=resolver; this.tree=tree; }
    String root() { return DocumentsContract.getTreeDocumentId(tree); }
    /** The named files and folders directly in folder id. */
    List<Entry> list(String id) throws IOException {
        List<Entry> entries=new ArrayList<>();
        String[] projection={DocumentsContract.Document.COLUMN_DOCUMENT_ID,
                DocumentsContract.Document.COLUMN_DISPLAY_NAME,
                DocumentsContract.Document.COLUMN_MIME_TYPE};
        try (Cursor cursor=resolver.query(DocumentsContract.buildChildDocumentsUriUsingTree(tree,id),
                projection,null,null,null)) {
            if (cursor==null) throw new IOException("Provider cannot list selected folder");
            while (cursor.moveToNext()) {
                String name=cursor.getString(1);
                if (name!=null) entries.add(new Entry(cursor.getString(0),name,
                        DocumentsContract.Document.MIME_TYPE_DIR.equals(cursor.getString(2))));
            }
        }
        return entries;
    }
    InputStream open(String id) throws IOException {
        return resolver.openInputStream(DocumentsContract.buildDocumentUriUsingTree(tree,id));
    }
}
