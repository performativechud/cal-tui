BIN   := cal-tui
PREFIX?= $(HOME)/.local/bin

.PHONY: build install uninstall test run clean

build:
	go build -o $(BIN) .

# Make `cal-tui` callable from anywhere. ~/.local/bin is on most PATHs.
install: build
	install -d $(PREFIX)
	install -m 0755 $(BIN) $(PREFIX)/$(BIN)
	@echo "Installed $(PREFIX)/$(BIN) — run 'cal-tui'"

uninstall:
	rm -f $(PREFIX)/$(BIN)
	@echo "Removed $(PREFIX)/$(BIN)"

test:
	go test ./...

run:
	go run .

clean:
	rm -f $(BIN)
