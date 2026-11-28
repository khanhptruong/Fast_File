.phony: clean

BUILDDIR = build
PROG = $(BUILDDIR)/ff

$(PROG): main.go
	go build -o $@

rebuild: clean $(PROG)

clean:
	$(RM) .fastfile/fastfile.db $(PROG)