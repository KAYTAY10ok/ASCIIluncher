//go:build darwin && cgo

package macos

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -mmacosx-version-min=11.0
#cgo LDFLAGS: -framework Cocoa -framework QuartzCore -framework CoreText -mmacosx-version-min=11.0
#include <stdlib.h>
#include <string.h>
#import <Cocoa/Cocoa.h>
#import <QuartzCore/QuartzCore.h>
#import <CoreText/CoreText.h>

// ---- overlay view & panel ------------------------------------------------

@interface ALView : NSView
@property (atomic) BOOL clicked;
@end

@implementation ALView
- (BOOL)acceptsFirstMouse:(NSEvent *)event { return YES; }
- (void)mouseDown:(NSEvent *)event { self.clicked = YES; }
@end

@interface ALPanel : NSPanel
@end

@implementation ALPanel
- (BOOL)canBecomeKeyWindow { return NO; }
- (BOOL)canBecomeMainWindow { return NO; }
@end

static int al_inited = 0;

static int mac_init(void) {
	@autoreleasepool {
		if (al_inited) return 1;
		if (![NSThread isMainThread]) return 0;
		[NSApplication sharedApplication];
		// No Dock icon, no menu bar, never becomes the active app.
		[NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
		[NSApp finishLaunching];
		al_inited = 1;
		return 1;
	}
}

static void mac_pump(double wait) {
	@autoreleasepool {
		NSDate *until = wait > 0 ? [NSDate dateWithTimeIntervalSinceNow:wait] : [NSDate distantPast];
		NSEvent *e = [NSApp nextEventMatchingMask:NSEventMaskAny untilDate:until inMode:NSDefaultRunLoopMode dequeue:YES];
		while (e != nil) {
			[NSApp sendEvent:e];
			e = [NSApp nextEventMatchingMask:NSEventMaskAny untilDate:[NSDate distantPast] inMode:NSDefaultRunLoopMode dequeue:YES];
		}
	}
}

// ---- applications --------------------------------------------------------

static NSString *al_clean(NSString *s) {
	if (s == nil) return @"";
	s = [s stringByReplacingOccurrencesOfString:@"\t" withString:@" "];
	return [s stringByReplacingOccurrencesOfString:@"\n" withString:@" "];
}

static char *mac_running(void) {
	@autoreleasepool {
		NSMutableString *out = [NSMutableString string];
		for (NSRunningApplication *a in [[NSWorkspace sharedWorkspace] runningApplications]) {
			if (a.activationPolicy != NSApplicationActivationPolicyRegular) continue;
			double age = a.launchDate != nil ? -[a.launchDate timeIntervalSinceNow] : -1;
			[out appendFormat:@"%d\t%@\t%@\t%.3f\t%@\n", (int)a.processIdentifier,
				al_clean(a.bundleIdentifier), al_clean(a.localizedName), age, al_clean(a.bundleURL.path)];
		}
		return strdup(out.UTF8String);
	}
}

static char *mac_app_path(const char *bundleID) {
	@autoreleasepool {
		NSString *bid = [NSString stringWithUTF8String:bundleID];
		NSURL *u = [[NSWorkspace sharedWorkspace] URLForApplicationWithBundleIdentifier:bid];
		if (u == nil || u.path == nil) return NULL;
		return strdup(u.path.UTF8String);
	}
}

// ---- screen --------------------------------------------------------------

static void mac_mouse_screen(double *out) {
	@autoreleasepool {
		NSPoint m = [NSEvent mouseLocation];
		NSScreen *scr = nil;
		for (NSScreen *s in [NSScreen screens]) {
			if (NSMouseInRect(m, s.frame, NO)) { scr = s; break; }
		}
		if (scr == nil) scr = [NSScreen mainScreen];
		if (scr == nil) scr = [NSScreen screens].firstObject;
		NSRect f = scr != nil ? scr.visibleFrame : NSMakeRect(0, 0, 1440, 900);
		out[0] = f.origin.x; out[1] = f.origin.y;
		out[2] = f.size.width; out[3] = f.size.height;
		out[4] = scr != nil ? scr.backingScaleFactor : 2;
	}
}

// ---- font ----------------------------------------------------------------

// al_font returns a monospaced font: the named one if it is installed,
// otherwise (empty name) the system's monospaced font, SF Mono.
static CTFontRef al_font(const char *name, double size) {
	if (name != NULL && name[0] != 0) {
		NSString *want = [[NSString stringWithUTF8String:name] lowercaseString];
		CTFontRef f = CTFontCreateWithName((__bridge CFStringRef)[NSString stringWithUTF8String:name], size, NULL);
		if (f == NULL) return NULL;
		NSString *fam = CFBridgingRelease(CTFontCopyFamilyName(f));
		NSString *ps = CFBridgingRelease(CTFontCopyPostScriptName(f));
		NSString *full = CFBridgingRelease(CTFontCopyFullName(f));
		BOOL same = [fam.lowercaseString isEqualToString:want] || [ps.lowercaseString isEqualToString:want] ||
			[full.lowercaseString isEqualToString:want];
		BOOL mono = (CTFontGetSymbolicTraits(f) & kCTFontTraitMonoSpace) != 0;
		if (same && mono) return f;
		CFRelease(f);
		return NULL;
	}
	NSFont *nf = [NSFont monospacedSystemFontOfSize:size weight:NSFontWeightRegular];
	if (nf != nil) return (CTFontRef)CFBridgingRetain(nf);
	return CTFontCreateWithName(CFSTR("Menlo-Regular"), size, NULL);
}

static int mac_font_metrics(const char *name, double *out) {
	@autoreleasepool {
		CTFontRef f = al_font(name, 100);
		if (f == NULL) return 0;
		UniChar c = 'M';
		CGGlyph g = 0;
		CTFontGetGlyphsForCharacters(f, &c, &g, 1);
		CGSize adv = CGSizeZero;
		CTFontGetAdvancesForGlyphs(f, kCTFontOrientationHorizontal, &g, &adv, 1);
		out[0] = adv.width / 100;
		out[1] = CTFontGetAscent(f) / 100;
		out[2] = CTFontGetDescent(f) / 100;
		CFRelease(f);
		return adv.width > 0;
	}
}

// mac_font_atlas draws characters 32..126 white on black, one cw×ch 8-bit
// coverage map after the other.
static int mac_font_atlas(const char *name, double size, int cw, int ch, double baseline, unsigned char *out) {
	@autoreleasepool {
		CTFontRef f = al_font(name, size);
		if (f == NULL) return 0;
		size_t stride = ((size_t)cw + 15) & ~(size_t)15;
		unsigned char *buf = calloc(stride * (size_t)ch, 1);
		CGColorSpaceRef gray = CGColorSpaceCreateDeviceGray();
		for (int i = 0; i < 95; i++) {
			memset(buf, 0, stride * (size_t)ch);
			CGContextRef ctx = CGBitmapContextCreate(buf, cw, ch, 8, stride, gray, (CGBitmapInfo)kCGImageAlphaNone);
			if (ctx == NULL) continue;
			CGContextSetShouldAntialias(ctx, true);
			CGContextSetShouldSmoothFonts(ctx, false);
			CGContextSetGrayFillColor(ctx, 1, 1);
			UniChar c = (UniChar)(32 + i);
			CGGlyph g = 0;
			if (CTFontGetGlyphsForCharacters(f, &c, &g, 1)) {
				CGPoint pos = CGPointMake(0, baseline);
				CTFontDrawGlyphs(f, &g, &pos, 1, ctx);
			}
			CGContextFlush(ctx);
			CGContextRelease(ctx);
			for (int y = 0; y < ch; y++) {
				memcpy(out + ((size_t)i * ch + y) * cw, buf + (size_t)y * stride, (size_t)cw);
			}
		}
		CGColorSpaceRelease(gray);
		free(buf);
		CFRelease(f);
		return 1;
	}
}

// ---- overlay window ------------------------------------------------------

static void *mac_window_open(double x, double y, double w, double h) {
	@autoreleasepool {
		ALPanel *p = [[ALPanel alloc] initWithContentRect:NSMakeRect(x, y, w, h)
			styleMask:NSWindowStyleMaskBorderless | NSWindowStyleMaskNonactivatingPanel
			backing:NSBackingStoreBuffered defer:NO];
		p.opaque = NO;
		p.backgroundColor = [NSColor clearColor];
		p.hasShadow = NO; // the panel draws its own soft shadow
		p.level = NSStatusWindowLevel;
		p.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces |
			NSWindowCollectionBehaviorFullScreenAuxiliary | NSWindowCollectionBehaviorStationary |
			NSWindowCollectionBehaviorIgnoresCycle;
		p.hidesOnDeactivate = NO;
		p.releasedWhenClosed = NO;
		p.floatingPanel = YES;
		p.becomesKeyOnlyIfNeeded = YES;
		p.alphaValue = 0;
		ALView *v = [[ALView alloc] initWithFrame:NSMakeRect(0, 0, w, h)];
		v.wantsLayer = YES;
		v.layer.contentsGravity = kCAGravityResize;
		v.layer.opaque = NO;
		p.contentView = v;
		[p orderFrontRegardless];
		return (__bridge_retained void *)p;
	}
}

static void mac_window_present(void *w, const void *px, int pw, int ph, double scale, double alpha) {
	@autoreleasepool {
		ALPanel *p = (__bridge ALPanel *)w;
		CFDataRef data = CFDataCreate(NULL, (const UInt8 *)px, (CFIndex)pw * ph * 4);
		CGDataProviderRef dp = CGDataProviderCreateWithCFData(data);
		CGColorSpaceRef cs = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
		CGImageRef img = CGImageCreate(pw, ph, 8, 32, (size_t)pw * 4, cs,
			kCGBitmapByteOrder32Little | (CGBitmapInfo)kCGImageAlphaPremultipliedFirst,
			dp, NULL, false, kCGRenderingIntentDefault);
		[CATransaction begin];
		[CATransaction setDisableActions:YES];
		CALayer *layer = p.contentView.layer;
		layer.contentsScale = scale;
		layer.contents = (__bridge id)img;
		[CATransaction commit];
		p.alphaValue = alpha;
		CGImageRelease(img);
		CGColorSpaceRelease(cs);
		CGDataProviderRelease(dp);
		CFRelease(data);
	}
}

static int mac_window_clicked(void *w) {
	ALPanel *p = (__bridge ALPanel *)w;
	ALView *v = (ALView *)p.contentView;
	BOOL c = v.clicked;
	v.clicked = NO;
	return c ? 1 : 0;
}

static void mac_window_close(void *w) {
	@autoreleasepool {
		ALPanel *p = (__bridge_transfer ALPanel *)w;
		[p orderOut:nil];
		[p close];
	}
}
*/
import "C"

import (
	"errors"
	"time"
	"unsafe"
)

// Init prepares Cocoa for windows (no Dock icon, never takes focus). It
// must be called from the main thread: package main locks it in init.
func Init() error {
	if C.mac_init() == 0 {
		return errors.New("macos: Cocoa must run on the main thread")
	}
	return nil
}

// Pump handles pending window-server events, waiting up to wait for one.
func Pump(wait time.Duration) { C.mac_pump(C.double(wait.Seconds())) }

// Running lists the regular applications currently running.
func Running() []RunningApp {
	cs := C.mac_running()
	if cs == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(cs))
	return parseRunning(C.GoString(cs))
}

// AppPath finds an installed application from its bundle identifier.
func AppPath(bundleID string) string {
	cb := C.CString(bundleID)
	defer C.free(unsafe.Pointer(cb))
	cs := C.mac_app_path(cb)
	if cs == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(cs))
	return C.GoString(cs)
}

// MouseScreen describes the display under the mouse pointer.
func MouseScreen() Screen {
	var out [5]C.double
	C.mac_mouse_screen(&out[0])
	return Screen{X: float64(out[0]), Y: float64(out[1]), W: float64(out[2]), H: float64(out[3]), Scale: float64(out[4])}
}

// Metrics measures a monospaced font ("" is the system's, SF Mono).
func Metrics(name string) (FontMetrics, bool) {
	cn := C.CString(name)
	defer C.free(unsafe.Pointer(cn))
	var out [3]C.double
	if C.mac_font_metrics(cn, &out[0]) == 0 {
		return FontMetrics{}, false
	}
	return FontMetrics{Adv: float64(out[0]), Asc: float64(out[1]), Desc: float64(out[2])}, true
}

// Atlas rasterises printable ASCII, one cw×ch coverage map per character.
func Atlas(name string, size float64, cw, ch int, baseline float64) ([128][]uint8, bool) {
	var glyphs [128][]uint8
	cn := C.CString(name)
	defer C.free(unsafe.Pointer(cn))
	buf := make([]byte, 95*cw*ch)
	if C.mac_font_atlas(cn, C.double(size), C.int(cw), C.int(ch), C.double(baseline), (*C.uchar)(unsafe.Pointer(&buf[0]))) == 0 {
		return glyphs, false
	}
	for i := 0; i < 95; i++ {
		glyphs[32+i] = buf[i*cw*ch : (i+1)*cw*ch]
	}
	return glyphs, true
}

// Window is a borderless, transparent, click-to-skip overlay panel.
type Window struct{ p unsafe.Pointer }

// OpenWindow creates the panel, in points, without activating anything.
func OpenWindow(x, y, w, h float64) (*Window, error) {
	p := C.mac_window_open(C.double(x), C.double(y), C.double(w), C.double(h))
	if p == nil {
		return nil, errors.New("macos: could not create the overlay window")
	}
	return &Window{p: p}, nil
}

// Present shows premultiplied BGRA pixels at the given opacity.
func (w *Window) Present(px []uint32, pw, ph int, scale, alpha float64) {
	if len(px) < pw*ph || pw == 0 || ph == 0 {
		return
	}
	C.mac_window_present(w.p, unsafe.Pointer(&px[0]), C.int(pw), C.int(ph), C.double(scale), C.double(alpha))
}

// Clicked reports a click since the last call.
func (w *Window) Clicked() bool { return C.mac_window_clicked(w.p) != 0 }

// Close removes the panel.
func (w *Window) Close() {
	if w.p != nil {
		C.mac_window_close(w.p)
		w.p = nil
	}
}
