//go:build darwin

package native

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework CoreText
#import <Cocoa/Cocoa.h>
#import <CoreText/CoreText.h>

static void *lookNewsSystemFontData(int style) {
  @autoreleasepool {
    NSFontWeight weight = (style & 1) != 0 ? NSFontWeightBold : NSFontWeightMedium;
    NSFont *font = (style & 4) != 0
      ? [NSFont monospacedSystemFontOfSize:0 weight:weight]
      : [NSFont systemFontOfSize:0 weight:weight];
    if ((style & 2) != 0) {
      font = [[NSFontManager sharedFontManager] convertFont:font toHaveTrait:NSItalicFontMask];
    }
    if (!font) return NULL;

    CTFontRef coreTextFont = (CTFontRef)CFRetain((__bridge CFTypeRef)font);

    CFURLRef fontURL = (CFURLRef)CTFontCopyAttribute(coreTextFont, kCTFontURLAttribute);
    void *result = NULL;
    if (fontURL) {
      NSData *data = [NSData dataWithContentsOfURL:(__bridge NSURL *)fontURL
                                          options:NSDataReadingMappedIfSafe
                                            error:nil];
      if (data.length > 0) {
        result = (void *)CFRetain((__bridge CFDataRef)data);
      }
      CFRelease(fontURL);
    }
    CFRelease(coreTextFont);
    return result;
  }
}

static CFIndex lookNewsSystemFontDataLength(void *data) {
  return CFDataGetLength((CFDataRef)data);
}

static const UInt8 *lookNewsSystemFontDataBytes(void *data) {
  return CFDataGetBytePtr((CFDataRef)data);
}

static void lookNewsReleaseSystemFontData(void *data) {
  if (data) CFRelease((CFDataRef)data);
}
*/
import "C"

import (
	"sync"
	"unsafe"

	"fyne.io/fyne/v2"
)

const maxSystemFontResourceSize = 64 << 20

var macSystemFonts = struct {
	sync.Mutex
	resources map[fyne.TextStyle]fyne.Resource
	attempted map[fyne.TextStyle]bool
}{
	resources: make(map[fyne.TextStyle]fyne.Resource),
	attempted: make(map[fyne.TextStyle]bool),
}

// SystemFontResource loads the macOS system font file for Fyne's text renderer.
func SystemFontResource(style fyne.TextStyle) fyne.Resource {
	if style.Symbol {
		return nil
	}

	macSystemFonts.Lock()
	defer macSystemFonts.Unlock()
	if macSystemFonts.attempted[style] {
		return macSystemFonts.resources[style]
	}
	macSystemFonts.attempted[style] = true

	data := loadMacSystemFontData(style)
	if len(data) == 0 {
		return nil
	}
	resource := fyne.NewStaticResource(macSystemFontResourceName(style), data)
	macSystemFonts.resources[style] = resource
	return resource
}

func loadMacSystemFontData(style fyne.TextStyle) []byte {
	flags := 0
	if style.Bold {
		flags |= 1
	}
	if style.Italic {
		flags |= 2
	}
	if style.Monospace {
		flags |= 4
	}

	data := C.lookNewsSystemFontData(C.int(flags))
	if data == nil {
		return nil
	}
	defer C.lookNewsReleaseSystemFontData(data)

	length := C.lookNewsSystemFontDataLength(data)
	if length < 4 || length > C.CFIndex(maxSystemFontResourceSize) {
		return nil
	}
	content := C.lookNewsSystemFontDataBytes(data)
	if content == nil {
		return nil
	}
	return C.GoBytes(unsafe.Pointer(content), C.int(length))
}

func macSystemFontResourceName(style fyne.TextStyle) string {
	family := "SF-Pro"
	if style.Monospace {
		family = "SF-Mono"
	}
	weight := "Medium"
	switch {
	case style.Bold && style.Italic:
		weight = "Bold-Italic"
	case style.Bold:
		weight = "Bold"
	case style.Italic:
		weight = "Medium-Italic"
	}
	return family + "-" + weight
}
