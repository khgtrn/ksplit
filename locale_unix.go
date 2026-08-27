//go:build !windows

package main

/*
#include <locale.h>
#include <langinfo.h>
#include <string.h>

// ksplit_ensure_utf8_locale makes the process locale UTF-8-aware before GLFW
// opens the X11 display. On X11, GLFW writes the legacy WM_NAME window
// property (read by some taskbars/docks) via a locale-aware conversion; in
// the "C"/POSIX locale that conversion mangles any non-ASCII title (Vietnamese
// diacritics, "—") into mojibake, even though the EWMH _NET_WM_NAME property
// (used by the window decoration itself) is always correct UTF-8 regardless.
// Respect the environment's locale (LANG/LC_ALL) when it is already UTF-8;
// otherwise fall back to "C.UTF-8", which ships with glibc and needs no
// locale-gen, so the fix works even when the process is launched with no
// locale environment at all (e.g. double-clicked from a file manager).
static void ksplit_ensure_utf8_locale(void) {
    setlocale(LC_ALL, "");
    const char *codeset = nl_langinfo(CODESET);
    if (codeset == NULL || (strcmp(codeset, "UTF-8") != 0 && strcmp(codeset, "UTF8") != 0)) {
        setlocale(LC_ALL, "C.UTF-8");
    }
}
*/
import "C"

func init() {
	C.ksplit_ensure_utf8_locale()
}
