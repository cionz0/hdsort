//go:build darwin

#import <Cocoa/Cocoa.h>

extern void hdsortAboutClicked(void);

@interface HdsortAboutTarget : NSObject
- (void)about:(id)sender;
@end

@implementation HdsortAboutTarget
- (void)about:(id)sender {
	hdsortAboutClicked();
}
@end

static HdsortAboutTarget *hdsortAboutTarget;

static void hdsortInsertAboutItem(void) {
	NSMenu *bar = [NSApp mainMenu];
	if (bar == nil || [bar numberOfItems] == 0) {
		return;
	}
	NSMenu *appMenu = [[bar itemAtIndex:0] submenu];
	if (appMenu == nil) {
		return;
	}
	if ([appMenu itemWithTitle:@"About hdsort"] != nil) {
		return;
	}
	if (hdsortAboutTarget == nil) {
		hdsortAboutTarget = [HdsortAboutTarget new];
	}
	NSMenuItem *about = [[NSMenuItem alloc] initWithTitle:@"About hdsort"
													action:@selector(about:)
											 keyEquivalent:@""];
	[about setTarget:hdsortAboutTarget];
	[appMenu insertItem:about atIndex:0];
}

void hdsortInstallAboutItem(void) {
	[[NSNotificationCenter defaultCenter]
		addObserverForName:NSApplicationDidFinishLaunchingNotification
					object:nil
					 queue:[NSOperationQueue mainQueue]
				usingBlock:^(NSNotification *note) {
					hdsortInsertAboutItem();
				}];
}
