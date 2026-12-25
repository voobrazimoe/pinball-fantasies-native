package io.github.voobrazimoe.trilogy;

import android.net.Uri;
import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.util.LinkedHashMap;
import java.util.Map;

/** The imported DOS files, and the bundled demo's own private copy. */
final class FantasiesData implements GameData {
    private final HostActivity host;
    private final DataImport importer, demo;
    FantasiesData(HostActivity host) {
        this.host=host;
        File state=new File(host.getFilesDir(),"State");
        importer=new DataImport(host.getNoBackupFilesDir(),state,new Engine());
        demo=new DataImport(new File(host.getNoBackupFilesDir(),"Demo"),state,new Engine());
    }
    private final class Engine implements DataImport.Engine {
        public void validate(File data,File state) throws IOException { host.engineCall(0,data,state); }
        public void adopted() { host.diagnostic("A2_DATA_ADOPTED"); }
        public void stop() throws IOException { host.engineCall(2,null,null); }
        public void bootstrap(File data,File state) throws IOException { host.engineCall(1,data,state); }
    }
    private DataImport.Source assets(String directory) throws IOException {
        String[] names=host.getAssets().list(directory);
        if (names==null || names.length==0) return null;
        return new DataImport.Source() {
            public Map<String,String> entries() {
                Map<String,String> entries=new LinkedHashMap<>();
                for (String name:names) entries.put(name,directory+"/"+name);
                return entries;
            }
            public InputStream open(String id) throws IOException { return host.getAssets().open(id); }
        };
    }
    public boolean start() throws IOException {
        importer.recover();
        importer.bootstrap(assets("personal-data"));
        return importer.data().exists();
    }
    /** The bundled demo runs from its own private copy, never as the imported game,
        so the choice returns on the next launch until the full game is imported. */
    public void second() throws IOException {
        demo.recover();
        demo.bootstrap(assets("demo"));
    }
    public void folder(Uri tree) throws IOException {
        Documents documents=new Documents(host.getContentResolver(),tree);
        importer.install(new DataImport.Source() {
            public Map<String,String> entries() throws IOException {
                Map<String,String> entries=new LinkedHashMap<>();
                for (Documents.Entry entry:documents.list(documents.root()))
                    if (!entry.folder && entries.put(entry.name,entry.id)!=null)
                        throw new IOException("Ambiguous filename: "+entry.name);
                return entries;
            }
            public InputStream open(String id) throws IOException { return documents.open(id); }
        },new File(host.getCacheDir(),"original"),HostActivity::findOriginal);
    }
    public String failure(String detail) { return ImportMessages.failure(detail); }
}
