.phony: all clean

BUILDDIR = build
PROG = $(BUILDDIR)/ff
DEPS := $(shell find internal -type f \( -name "*.go" -o -name "*.sql" \))

all: $(PROG)

$(PROG): main.go $(DEPS)
	CGO_ENABLED=0 go build -o $@

clean:
	$(RM) $(PROG)