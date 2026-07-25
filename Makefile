.PHONY: help list list-debug fmt compile-labs compile-fixed run-lab run-buggy run-fixed race-lab race-fixed

help:
	@echo "Targets:"
	@echo "  make list                       # list implementation labs"
	@echo "  make list-debug                 # list debugging/fixing labs"
	@echo "  make run-lab LAB=001            # run implementation lab by number"
	@echo "  make run-buggy LAB=001          # run buggy version by number"
	@echo "  make run-fixed LAB=001          # run fixed version by number"
	@echo "  make race-lab LAB=001           # run implementation lab with race detector"
	@echo "  make race-fixed LAB=001         # run fixed debug lab with race detector"
	@echo "  make compile-labs               # compile all implementation labs"
	@echo "  make compile-fixed              # compile all fixed debug labs"
	@echo "  make fmt                        # gofmt all Go code"

list:
	@find labs -mindepth 1 -maxdepth 1 -type d | sort

list-debug:
	@find debugging -mindepth 1 -maxdepth 1 -type d | sort

fmt:
	@gofmt -w $$(find . -name '*.go')

compile-labs:
	@for d in $$(find labs -mindepth 1 -maxdepth 1 -type d | sort); do 		echo "==> $$d"; go test ./$$d || exit 1; 	done

compile-fixed:
	@for d in $$(find debugging -mindepth 2 -maxdepth 2 -type d -name fixed | sort); do 		echo "==> $$d"; go test ./$$d || exit 1; 	done

run-lab:
	@if [ -z "$(LAB)" ]; then echo "Usage: make run-lab LAB=001"; exit 1; fi
	@d=$$(find labs -maxdepth 1 -type d -name "$(LAB)_*" | head -n 1); 	if [ -z "$$d" ]; then echo "No lab $(LAB)"; exit 1; fi; 	echo "==> $$d"; go run ./$$d

race-lab:
	@if [ -z "$(LAB)" ]; then echo "Usage: make race-lab LAB=001"; exit 1; fi
	@d=$$(find labs -maxdepth 1 -type d -name "$(LAB)_*" | head -n 1); 	if [ -z "$$d" ]; then echo "No lab $(LAB)"; exit 1; fi; 	echo "==> race $$d"; go run -race ./$$d

run-buggy:
	@if [ -z "$(LAB)" ]; then echo "Usage: make run-buggy LAB=001"; exit 1; fi
	@d=$$(find debugging -maxdepth 1 -type d -name "$(LAB)_*" | head -n 1); 	if [ -z "$$d" ]; then echo "No debug lab $(LAB)"; exit 1; fi; 	echo "==> $$d/buggy"; go run ./$$d/buggy

run-fixed:
	@if [ -z "$(LAB)" ]; then echo "Usage: make run-fixed LAB=001"; exit 1; fi
	@d=$$(find debugging -maxdepth 1 -type d -name "$(LAB)_*" | head -n 1); 	if [ -z "$$d" ]; then echo "No debug lab $(LAB)"; exit 1; fi; 	echo "==> $$d/fixed"; go run ./$$d/fixed

race-fixed:
	@if [ -z "$(LAB)" ]; then echo "Usage: make race-fixed LAB=001"; exit 1; fi
	@d=$$(find debugging -maxdepth 1 -type d -name "$(LAB)_*" | head -n 1); 	if [ -z "$$d" ]; then echo "No debug lab $(LAB)"; exit 1; fi; 	echo "==> race $$d/fixed"; go run -race ./$$d/fixed
