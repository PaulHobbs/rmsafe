package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation
#import <Foundation/Foundation.h>

int moveToTrash(const char* path) {
    @autoreleasepool {
        NSString* filePath = [NSString stringWithUTF8String:path];
        NSURL* url = [NSURL fileURLWithPath:filePath];
        NSError* error = nil;
        // This is the native macOS API for trashing files
        BOOL success = [[NSFileManager defaultManager] trashItemAtURL:url resultingItemURL:nil error:&error];
        return success ? 0 : 1;
    }
}
*/
import "C"
import (
	"fmt"
	"os"
	"path/filepath"
	"unsafe"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: rmsafe <file1> <file2> ...")
		os.Exit(1)
	}

	for _, arg := range os.Args[1:] {
		absPath, err := filepath.Abs(arg)
		if err != nil {
			fmt.Printf("Error resolving path for %s: %v\n", arg, err)
			continue
		}

		// Check if file exists
		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			fmt.Printf("Skipping (not found): %s\n", arg)
			continue
		}

		// Convert Go string to C string
		cPath := C.CString(absPath)
		result := C.moveToTrash(cPath)
		C.free(unsafe.Pointer(cPath))

		if result == 0 {
			fmt.Printf("Trashed: %s\n", filepath.Base(absPath))
		} else {
			fmt.Printf("Failed to trash: %s\n", filepath.Base(absPath))
		}
	}
}
