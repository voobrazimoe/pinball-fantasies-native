#import "pf_storage.h"
#import <AppKit/AppKit.h>
#include "../../trilogy/hostabi/abi.h"
static NSError *failure(NSString *text) {
    return [NSError errorWithDomain:@"PinballFantasies.Import" code:1
        userInfo:@{NSLocalizedDescriptionKey:text}];
}
NSArray<NSString *> *pf_required_assets(void) {
    return @[@"INTRO.PRG",@"INTRO.MOD",@"MOD2.MOD",@"TABLE1.PRG",@"TABLE1.MOD",
             @"TABLE2.PRG",@"TABLE2.MOD",@"TABLE3.PRG",@"TABLE3.MOD",@"TABLE4.PRG",@"TABLE4.MOD"];
}
NSArray<NSString *> *pf_demo_assets(void) {
    return @[@"INTRO.PRG",@"INTRO.MOD",@"MOD2.MOD",@"TABLE1.PRG",@"TABLE1.MOD"];
}
/* Names match like the desktop and Android importers, also on case-sensitive
   volumes: an exact upper-case name wins, otherwise a single case-insensitive
   match; several case variants of one name are ambiguous (NSNull). */
static NSDictionary *source_names(NSString *source) {
    NSArray<NSString *> *entries=[NSFileManager.defaultManager contentsOfDirectoryAtPath:source error:NULL];
    NSMutableDictionary *names=[NSMutableDictionary new];
    for (NSString *entry in entries) {
        NSString *upper=entry.uppercaseString;
        id prior=names[upper];
        if ([entry isEqualToString:upper] || !prior) names[upper]=entry;
        else if (![prior isEqual:upper]) names[upper]=NSNull.null;
    }
    return names;
}
static NSString *source_path(NSDictionary *names,NSString *source,NSString *name,NSError **error) {
    id entry=names[name];
    if (entry==NSNull.null) {
        if (error) *error=failure([NSString stringWithFormat:@"Ambiguous filename: %@",name]);
        return nil;
    }
    return [source stringByAppendingPathComponent:entry ?: name];
}
/* A folder without any TABLE2-4.PRG is offered as the official 10-minute
   Party Land demo. The shared engine alone decides whether it is that demo. */
NSArray<NSString *> *pf_installation_assets(NSString *source) {
    NSDictionary *names=source_names(source);
    for (NSString *name in @[@"TABLE2.PRG",@"TABLE3.PRG",@"TABLE4.PRG"])
        if (names[name]) return pf_required_assets();
    return pf_demo_assets();
}
NSString *pf_support_path(NSString *base) { return [base stringByAppendingPathComponent:@"PinballFantasies"]; }
BOOL pf_validate_assets(NSString *data,NSError **error) {
    NSFileManager *fm=NSFileManager.defaultManager;
    NSString *state=[NSTemporaryDirectory() stringByAppendingPathComponent:NSUUID.UUID.UUIDString];
    if (![fm createDirectoryAtPath:state withIntermediateDirectories:NO attributes:@{NSFilePosixPermissions:@0700} error:error]) return NO;
    char message[1024]={0};
    uint64_t engine=pf_engine_create((char *)data.fileSystemRepresentation,(char *)state.fileSystemRepresentation,0,message,sizeof(message));
    BOOL valid=engine!=0;
    if (engine && pf_engine_destroy(engine)!=PF_OK) { valid=NO; strcpy(message,"Shared settings validation failed"); }
    [fm removeItemAtPath:state error:NULL];
    if (!valid && error) *error=failure([NSString stringWithUTF8String:message]);
    return valid;
}
static BOOL regular(NSString *path,NSError **error) {
    NSURL *url=[NSURL fileURLWithPath:path]; NSNumber *file=nil,*link=nil;
    if (![url getResourceValue:&file forKey:NSURLIsRegularFileKey error:error] ||
        ![url getResourceValue:&link forKey:NSURLIsSymbolicLinkKey error:error]) return NO;
    if (!file.boolValue || link.boolValue) {
        if (error) *error=failure([NSString stringWithFormat:@"Select a regular original file: %@",path.lastPathComponent]);
        return NO;
    }
    return YES;
}
BOOL pf_import_assets(NSString *source,NSString *destination,PFValidateAssets validate,NSError **error) {
    NSFileManager *fm=NSFileManager.defaultManager;
    NSString *parent=destination.stringByDeletingLastPathComponent;
    NSString *stage=[parent stringByAppendingPathComponent:[@".import-" stringByAppendingString:NSUUID.UUID.UUIDString]];
    if (![fm createDirectoryAtPath:stage withIntermediateDirectories:NO attributes:@{NSFilePosixPermissions:@0700} error:error]) return NO;
    BOOL ok=NO;
    NSDictionary *present=source_names(source);
    NSMutableArray *names=[pf_installation_assets(source) mutableCopy];
    BOOL demo=![names containsObject:@"TABLE2.PRG"];
    if (present[@"PINBALL.CFG"]) [names addObject:@"PINBALL.CFG"];
    /* DOS high-score tables seed a full import, as on the desktop. They are only
       read: native scores are saved in State. The demo keeps no high scores. */
    for (NSString *name in @[@"TABLE1.HI",@"TABLE2.HI",@"TABLE3.HI",@"TABLE4.HI"])
        if (!demo && present[name]) [names addObject:name];
    for (NSString *name in names) {
        NSString *input=source_path(present,source,name,error);
        if (!input || !regular(input,error)) goto cleanup;
    }
    /* Copy only a compatible installation. Revalidate the isolated copies too,
       so a changed source during copying cannot publish an invalid import. */
    if (!validate(source,error)) goto cleanup;
    for (NSString *name in names) {
        NSString *input=source_path(present,source,name,error);
        if (!input || !regular(input,error) || ![fm copyItemAtPath:input toPath:[stage stringByAppendingPathComponent:name] error:error]) goto cleanup;
    }
    /* Shared Go layout compatibility, decoders and settings semantics are authoritative. */
    if (!validate(stage,error)) goto cleanup;
    if ([fm fileExistsAtPath:destination]) {
        NSString *backup=[@".previous-" stringByAppendingString:NSUUID.UUID.UUIDString];
        BOOL result=[fm replaceItemAtURL:[NSURL fileURLWithPath:destination]
            withItemAtURL:[NSURL fileURLWithPath:stage] backupItemName:backup
            options:0 resultingItemURL:NULL error:error];
        if (!result) goto cleanup;
        [fm removeItemAtPath:[parent stringByAppendingPathComponent:backup] error:NULL];
        ok=YES;
    } else ok=[fm moveItemAtPath:stage toPath:destination error:error];
cleanup:
    if (!ok) [fm removeItemAtPath:stage error:NULL];
    return ok;
}
BOOL pf_import_original(NSString *chosen,NSString *destination,NSError **error) {
    NSFileManager *fm=NSFileManager.defaultManager;
    NSString *temp=[destination.stringByDeletingLastPathComponent
        stringByAppendingPathComponent:[@".unpack-" stringByAppendingString:NSUUID.UUID.UUIDString]];
    if (![fm createDirectoryAtPath:temp withIntermediateDirectories:NO attributes:@{NSFilePosixPermissions:@0700} error:error]) return NO;
    char found[4096]={0};
    BOOL ok=pf_find_original((char *)chosen.fileSystemRepresentation,(char *)temp.fileSystemRepresentation,found,sizeof(found))==PF_OK;
    if (ok) ok=pf_import_assets([fm stringWithFileSystemRepresentation:found length:strlen(found)],destination,pf_validate_assets,error);
    else if (error) *error=failure([NSString stringWithUTF8String:found] ?: @"The original game files were not found there");
    [fm removeItemAtPath:temp error:NULL];
    return ok;
}
BOOL pf_storage_prepare(NSString **data,NSString **state,NSError **error) {
    NSFileManager *fm=NSFileManager.defaultManager;
    NSURL *base=[fm URLForDirectory:NSApplicationSupportDirectory inDomain:NSUserDomainMask
                    appropriateForURL:nil create:YES error:error];
    if (!base) return NO;
    return pf_storage_prepare_at(base.path,NSBundle.mainBundle.resourcePath,data,state,error);
}
BOOL pf_storage_prepare_at(NSString *base,NSString *resources,NSString **data,NSString **state,NSError **error) {
    NSFileManager *fm=NSFileManager.defaultManager;
    NSString *root=pf_support_path(base);
    if (![fm createDirectoryAtPath:root withIntermediateDirectories:YES attributes:@{NSFilePosixPermissions:@0700} error:error]) return NO;
    *state=[root stringByAppendingPathComponent:@"State"];
    *data=[root stringByAppendingPathComponent:@"Data"];
    if (![fm createDirectoryAtPath:*state withIntermediateDirectories:YES attributes:@{NSFilePosixPermissions:@0700} error:error]) return NO;
    if ([fm fileExistsAtPath:*data] && pf_validate_assets(*data,NULL)) return YES;
    NSString *bundled=[resources stringByAppendingPathComponent:@"Data"];
    if ([fm fileExistsAtPath:bundled])
        return pf_import_assets(bundled,*data,pf_validate_assets,error);
    /* Public builds carry the official 10-minute demo. Playing it never
       counts as an import, so the choice returns until the full game is added. */
    NSString *demo=[resources stringByAppendingPathComponent:@"Demo"];
    BOOL hasDemo=[fm fileExistsAtPath:[demo stringByAppendingPathComponent:@"TABLE1.PRG"]];
    while (YES) {
        NSAlert *explanation=[NSAlert new]; explanation.messageText=@"Original game files are required";
        explanation.informativeText=hasDemo
            ? @"Import the full game from your original DOS Pinball Fantasies folder, a GOG installation or the GOG installer, or play the official 10-minute Party Land demo included with this app. Imported files are validated and copied to Application Support."
            : @"Select the folder containing your original DOS Pinball Fantasies INTRO.PRG, INTRO.MOD, MOD2.MOD and TABLE1–4 PRG/MOD files, or the official 10-minute Party Land demo (INTRO, MOD2 and TABLE1 files only). Validated files will be copied to Application Support. Game data is not included.";
        [explanation addButtonWithTitle:hasDemo?@"Import Full Game…":@"Choose Files…"];
        if (hasDemo) [explanation addButtonWithTitle:@"Play Demo"];
        [explanation addButtonWithTitle:@"Quit"];
        NSModalResponse choice=[explanation runModal];
        if (hasDemo && choice==NSAlertSecondButtonReturn) { *data=demo; return YES; }
        if (choice!=NSAlertFirstButtonReturn) return NO;
        NSOpenPanel *panel=[NSOpenPanel openPanel]; panel.canChooseDirectories=YES;
        panel.canChooseFiles=YES; panel.allowsMultipleSelection=NO;
        panel.message=@"Choose the original game folder, a GOG installation or the GOG installer";
        if ([panel runModal]!=NSModalResponseOK) { if (hasDemo) continue; return NO; }
        NSNumber *directory=nil;
        [panel.URL getResourceValue:&directory forKey:NSURLIsDirectoryKey error:NULL];
        NSString *source=directory.boolValue?panel.URL.path:panel.URL.path.stringByDeletingLastPathComponent;
        NSError *importError=nil;
        if (pf_import_original(panel.URL.path,*data,&importError)) return YES;
        if (source_names(source)[@"TABLE1.PRG"] && ![pf_installation_assets(source) containsObject:@"TABLE2.PRG"]) {
            if (hasDemo) importError=failure(@"This folder holds the 10-minute demo, which is already included. Choose the full game folder with INTRO.PRG and TABLE1–4.");
            else if (pf_import_assets(source,*data,pf_validate_assets,&importError)) return YES;
        }
        NSAlert *bad=[NSAlert new]; bad.messageText=@"These files could not be imported";
        bad.informativeText=importError.localizedDescription ?: @"Required original files were not validated";
        [bad runModal];
    }
}
NSString *pf_launcher_directory(void) {
    const char *value=getenv("RECOMPLAUNCHER_DATA");
    return value && *value ? [NSString stringWithUTF8String:value] : nil;
}
/* Under the launcher everything lives in its folder: PINBALL.CFG, the .HI
   files and settings.ini at the top (where the manifest's saves and config
   point), imported originals in Data. A skipped game folder means the demo. */
BOOL pf_storage_prepare_launcher(NSString *root,NSString *source,NSString *resources,
                                 NSString **data,NSString **state,NSError **error) {
    NSFileManager *fm=NSFileManager.defaultManager;
    if (![fm createDirectoryAtPath:root withIntermediateDirectories:YES attributes:@{NSFilePosixPermissions:@0700} error:error]) return NO;
    *state=root;
    *data=[root stringByAppendingPathComponent:@"Data"];
    if ([fm fileExistsAtPath:*data] && pf_validate_assets(*data,NULL)) return YES;
    if (source.length) {
        if (pf_import_original(source,*data,error)) return YES;
        if (error && !*error) *error=failure([NSString stringWithFormat:@"The game folder %@ doesn't hold the full DOS game (INTRO.PRG and TABLE1–4 PRG/MOD). Pick the right folder in RecompLauncher, or skip it to play the demo.",source]);
        return NO;
    }
    NSString *bundled=[resources stringByAppendingPathComponent:@"Data"];
    if ([fm fileExistsAtPath:bundled])
        return pf_import_assets(bundled,*data,pf_validate_assets,error);
    NSString *demo=[resources stringByAppendingPathComponent:@"Demo"];
    if ([fm fileExistsAtPath:[demo stringByAppendingPathComponent:@"TABLE1.PRG"]]) { *data=demo; return YES; }
    if (error) *error=failure(@"No game files: pick your DOS Pinball Fantasies folder in RecompLauncher.");
    return NO;
}
/* settings.ini's fullscreen=on/off, the same key the Windows and Linux builds use. */
static NSString *settings_path(NSString *state) { return [state stringByAppendingPathComponent:@"settings.ini"]; }
static BOOL fullscreen_key(NSString *line,NSString **value) {
    NSString *trimmed=[line stringByTrimmingCharactersInSet:NSCharacterSet.whitespaceCharacterSet];
    if ([trimmed hasPrefix:@";"] || [trimmed hasPrefix:@"#"]) return NO;
    NSRange eq=[trimmed rangeOfString:@"="];
    if (eq.location==NSNotFound) return NO;
    NSString *key=[[trimmed substringToIndex:eq.location] stringByTrimmingCharactersInSet:NSCharacterSet.whitespaceCharacterSet];
    if ([key caseInsensitiveCompare:@"fullscreen"]!=NSOrderedSame) return NO;
    if (value) *value=[[[trimmed substringFromIndex:eq.location+1] stringByTrimmingCharactersInSet:
        [NSCharacterSet characterSetWithCharactersInString:@" \t\""]] lowercaseString];
    return YES;
}
BOOL pf_launcher_fullscreen(NSString *state,BOOL *fullscreen) {
    NSString *text=[NSString stringWithContentsOfFile:settings_path(state) encoding:NSUTF8StringEncoding error:NULL];
    BOOL found=NO;
    for (NSString *line in [text componentsSeparatedByCharactersInSet:NSCharacterSet.newlineCharacterSet]) {
        NSString *value=nil;
        if (!fullscreen_key(line,&value)) continue;
        if ([value isEqualToString:@"on"]) { *fullscreen=YES; found=YES; }
        else if ([value isEqualToString:@"off"]) { *fullscreen=NO; found=YES; }
    }
    return found;
}
BOOL pf_launcher_save_fullscreen(NSString *state,BOOL fullscreen) {
    NSString *text=[NSString stringWithContentsOfFile:settings_path(state) encoding:NSUTF8StringEncoding error:NULL] ?: @"";
    NSString *setting=fullscreen?@"fullscreen=on":@"fullscreen=off";
    NSMutableString *out=[NSMutableString new]; BOOL set=NO;
    for (NSString *line in [text componentsSeparatedByString:@"\n"]) {
        if (!line.length) continue;
        if (fullscreen_key(line,NULL)) { if (!set) { [out appendFormat:@"%@\n",setting]; set=YES; } continue; }
        [out appendFormat:@"%@\n",line];
    }
    if (!set) [out appendFormat:@"%@\n",setting];
    return [out writeToFile:settings_path(state) atomically:YES encoding:NSUTF8StringEncoding error:NULL];
}
