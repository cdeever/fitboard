# The display's firmware. `make test` and `make pictures` need only a C
# compiler; the rest needs ESP-IDF, and a board.
#
# PORT has no default: another ESP32 may be plugged in, and flashing replaces
# what is on it. `ls /dev/cu.usbserial-*` shows them, `make board` asks one.
PORT ?=
# Slower than ESP-IDF would: the first board garbled data at 460800.
export ESPBAUD ?= 115200

# ESP-IDF's installer makes idf.py a shell function, which a recipe cannot see.
IDF_PY := $(if $(wildcard $(IDF_PATH)/tools/idf.py),python3 $(IDF_PATH)/tools/idf.py,idf.py)

.PHONY: help test pictures clean need-port build menuconfig board backup flash provision provision-check monitor

help:
	@echo "display - available targets"
	@echo
	@echo "  test             host tests: the message, the drawing, sleep and the events"
	@echo "  pictures         draw the screens to test/host/pictures, to look at"
	@echo "  clean            remove what the host tests made"
	@echo
	@echo "With ESP-IDF: . ~/.espressif/tools/activate_idf_v6.1.sh first"
	@echo "  build            the firmware"
	@echo "  menuconfig       the panel and the network"
	@echo "  provision-check  make the credentials' image, and touch no board"
	@echo
	@echo "With a board as well: PORT=/dev/cu.usbserial-..."
	@echo "  board            what is plugged in there; changes nothing on it"
	@echo "  backup           save the whole flash to backup/"
	@echo "  flash            write the firmware"
	@echo "  provision        write the WiFi key, broker account and CA, from the tenant"
	@echo "  monitor          follow its console"

test:
	$(MAKE) -C test/host test

pictures:
	$(MAKE) -C test/host pictures

clean:
	$(MAKE) -C test/host clean

need-port:
	@test -n "$(PORT)" || { echo "which board? PORT=/dev/cu.usbserial-..." >&2; exit 2; }

build:
	$(IDF_PY) build

menuconfig:
	$(IDF_PY) menuconfig

board: need-port
	python3 -m esptool -p "$(PORT)" flash-id

# Writing it back at 0x0 restores the board exactly.
backup: need-port
	mkdir -p backup && python3 -m esptool -p "$(PORT)" read-flash 0 ALL backup/board-$$(date +%Y%m%d-%H%M%S).bin

flash: need-port
	$(IDF_PY) -p "$(PORT)" flash

provision: need-port
	python3 tools/provision.py -p "$(PORT)"

provision-check:
	python3 tools/provision.py --dry-run

monitor: need-port
	$(IDF_PY) -p "$(PORT)" monitor
