.phony: all clean

BUILDDIR = build
PROG = $(BUILDDIR)/ff
DEPS := $(shell find internal -type f \( -name "*.go" -o -name "*.sql" \))

all: $(PROG)

$(PROG): main.go $(DEPS) $(BUILDDIR)
	CGO_ENABLED=0 go build -o $@

$(BUILDDIR):
	mkdir -p $@

clean:
	$(RM) $(PROG)
	$(RM) -r $(BUILDDIR)