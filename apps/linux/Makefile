CC ?= cc
CFLAGS ?= -std=c17 -O2 -Wall -Wextra -Werror -D_POSIX_C_SOURCE=200809L

CORE_CFLAGS := $(shell pkg-config --cflags gio-2.0 json-glib-1.0)
CORE_LIBS   := $(shell pkg-config --libs gio-2.0 json-glib-1.0) -lm
GTK_CFLAGS  := $(shell pkg-config --cflags gtk4 libadwaita-1 json-glib-1.0)
GTK_LIBS    := $(shell pkg-config --libs gtk4 libadwaita-1 json-glib-1.0) -lm

CORE_SRCS := src/bookmark_session.c src/theme.c src/reader_state.c src/rpc_client.c src/core_locator.c src/prefs.c
GTK_SRCS  := $(CORE_SRCS) src/window.c src/main.c
TEST_SRCS := $(CORE_SRCS) tests/test_core.c

.PHONY: all test clean

all: build/nemalo-gtk build/test_core

build:
	mkdir -p build

build/nemalo-gtk: $(GTK_SRCS) src/theme.h src/reader_state.h src/rpc_client.h src/core_locator.h src/prefs.h src/holdings_page.h src/bookmark_session.h src/window.h | build
	$(CC) $(CFLAGS) $(GTK_CFLAGS) $(GTK_SRCS) -o $@ $(GTK_LIBS)

build/test_core: $(TEST_SRCS) src/theme.h src/reader_state.h src/rpc_client.h src/core_locator.h src/prefs.h src/holdings_page.h src/bookmark_session.h | build
	$(CC) $(CFLAGS) $(CORE_CFLAGS) $(TEST_SRCS) -o $@ $(CORE_LIBS)

test: build/test_core
	./build/test_core

clean:
	rm -rf build
