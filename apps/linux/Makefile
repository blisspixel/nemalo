CC ?= cc
CFLAGS ?= -std=c17 -O2 -Wall -Wextra -Werror -D_POSIX_C_SOURCE=200809L

CORE_CFLAGS := $(shell pkg-config --cflags gio-2.0 json-glib-1.0)
CORE_LIBS   := $(shell pkg-config --libs gio-2.0 json-glib-1.0) -lm
GTK_CFLAGS  := $(shell pkg-config --cflags gtk4 libadwaita-1 json-glib-1.0)
GTK_LIBS    := $(shell pkg-config --libs gtk4 libadwaita-1 json-glib-1.0) -lm

CORE_SRCS := src/bookmark_session.c src/theme.c src/reader_state.c src/rpc_client.c src/core_locator.c src/prefs.c
GTK_SRCS  := $(CORE_SRCS) src/window.c src/main.c
TEST_SRCS := $(CORE_SRCS) tests/test_core.c

.PHONY: all test window-test clean

all: build/nemalo-gtk build/test_core

build:
	mkdir -p build

build/nemalo-gtk: $(GTK_SRCS) src/theme.h src/reader_state.h src/rpc_client.h src/core_locator.h src/prefs.h src/holdings_page.h src/bookmark_session.h src/window.h | build
	$(CC) $(CFLAGS) $(GTK_CFLAGS) $(GTK_SRCS) -o $@ $(GTK_LIBS)

build/test_core: $(TEST_SRCS) tests/epub_fixture.h src/theme.h src/reader_state.h src/rpc_client.h src/core_locator.h src/prefs.h src/holdings_page.h src/bookmark_session.h | build
	$(CC) $(CFLAGS) $(CORE_CFLAGS) $(TEST_SRCS) -o $@ $(CORE_LIBS)

test: build/test_core
	./build/test_core

build/test_window: $(CORE_SRCS) src/window.c $(wildcard src/*.h) tests/test_window.c tests/epub_fixture.h | build
	$(CC) $(CFLAGS) $(GTK_CFLAGS) $(CORE_SRCS) src/window.c tests/test_window.c -o $@ $(GTK_LIBS)

window-test: build/test_window
	@set -eu; test -x "$$NEMALO_TEST_BINARY"; \
	home=$$(mktemp -d); trap 'rm -rf -- "$$home"' EXIT; \
	env -i PATH=/usr/bin:/bin LANG=C.UTF-8 HOME="$$home" NEMALO_WINDOW_HOME="$$home" NEMALO_CORE_BIN="$$NEMALO_TEST_BINARY" \
	XDG_CONFIG_HOME="$$home/config" XDG_DATA_HOME="$$home/data" XDG_CACHE_HOME="$$home/cache" XDG_STATE_HOME="$$home/state" \
	XDG_RUNTIME_DIR="$$home" GDK_BACKEND=x11 GSK_RENDERER=cairo \
	timeout 90s xvfb-run -a -s '-screen 0 1600x1000x24' dbus-run-session -- ./build/test_window

clean:
	rm -rf build
