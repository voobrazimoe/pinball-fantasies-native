#import <Foundation/Foundation.h>
/* Each game implements these in its own hosts/macos/storage.m: where the
   original files (data) and the writable settings and scores (state) are. */
BOOL pf_storage_prepare(NSString **data,NSString **state,NSError **error);
/* RecompLauncher passes RECOMPLAUNCHER_DATA (the one folder the game may
   write in) and, when the player picked one, -data-dir=<DOS game folder>.
   A game without launcher support returns nil here. */
NSString *pf_launcher_directory(void);
BOOL pf_storage_prepare_launcher(NSString *root,NSString *source,NSString *resources,
                                 NSString **data,NSString **state,NSError **error);
BOOL pf_launcher_fullscreen(NSString *state,BOOL *fullscreen);
BOOL pf_launcher_save_fullscreen(NSString *state,BOOL fullscreen);
