APPNAME = emptyProStruct
# HOMEDIR := $(strip $(shell pwd)) # get the current directory，这个方式最后面会有空格
HOMEDIR := $(shell pwd | tr -d '[:space:]')

OUTPUTDIR = $(HOMEDIR)/output

all: prepare compile test package

prepare:
	echo $(HOMEDIR)
	mkdir -p $(OUTPUTDIR)
	git version > $(OUTPUTDIR)/version.txt
	go env > $(OUTPUTDIR)/env.txt
	go mod download > $(OUTPUTDIR)/mod.txt || go mod download -x > $(OUTPUTDIR)/mod.txt

compile:
	go build -o $(HOMEDIR)/bin/$(APPNAME)
	go build -o $(HOMEDIR)/bin/cli ./cmd

test:
	go test -race -v -coverprofile=coverage.txt -covermode=atomic ./...

package:
	$(shell rm -rf $(OUTPUTDIR))
	$(shell mkdir -p $(OUTPUTDIR))
	$(shell cp -a bin $(OUTPUTDIR)/bin)
	$(shell cp -a conf_online $(OUTPUTDIR)/conf)
	$(shell if [ -d "script" ]; then cp -r script $(OUTPUTDIR)/script; fi)

clean:
	rm -rf $(OUTPUTDIR)

.PHONY: all prepare compile test package clean