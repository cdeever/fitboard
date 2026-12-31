# Host tests for the half of the firmware that needs no hardware: reading the
# message, judging its age, drawing, and the event lines. cjson/ is cJSON 1.7.19, MIT, as the
# firmware gets it from the component registry; it is here for these alone.
CC      ?= cc
CFLAGS  ?= -std=c11 -Wall -Wextra -Werror -O2 -g -fsanitize=address,undefined
SRCDIR  := ../../main/app
INCLUDE := -I$(SRCDIR)/touch -I$(SRCDIR)/awake -I$(SRCDIR)/running -I$(SRCDIR)/ui -I$(SRCDIR)/events -Icjson
SOURCES := test_display.c $(SRCDIR)/running/running.c $(SRCDIR)/ui/draw.c $(SRCDIR)/ui/fonts.c \
           $(SRCDIR)/events/event_format.c $(SRCDIR)/awake/awake.c \
           $(SRCDIR)/touch/swipe.c $(SRCDIR)/touch/touch_map.c
HEADERS := $(wildcard $(SRCDIR)/*/*.h) cjson/cJSON.h
PICTURES ?= pictures

.PHONY: test pictures clean

test: run-tests
	./run-tests

pictures: run-tests
	mkdir -p $(PICTURES) && ./run-tests --pictures $(PICTURES)

run-tests: $(SOURCES) $(HEADERS) cJSON.o
	$(CC) $(CFLAGS) $(INCLUDE) -o $@ $(SOURCES) cJSON.o -lm

# Not ours to fix: macOS warns of its sprintf.
cJSON.o: cjson/cJSON.c cjson/cJSON.h
	$(CC) $(CFLAGS) -Wno-deprecated-declarations -c -o $@ $<

clean:
	rm -rf run-tests cJSON.o run-tests.dSYM $(PICTURES)
