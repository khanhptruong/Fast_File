.phony: clean

BUILDDIR = build
PROG = $(BUILDDIR)/ff
DEPS := $(shell find internal -type f \( -name "*.go" -o -name "*.sql" \))

all: $(PROG)

$(PROG): main.go $(DEPS)
	go build -o $@

clean:
	$(RM) $(PROG)