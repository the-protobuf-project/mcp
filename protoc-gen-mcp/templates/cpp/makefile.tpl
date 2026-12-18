{{- /* Copyright 2026 The Protobuf Project authors.
       SPDX-License-Identifier: Apache-2.0 */ -}}
{{ .Header }}
# Build: make (from cpp/) — binary outputs to cpp/server. This file delegates to cpp/.

.PHONY: all clean
all clean:
	$(MAKE) -C ../../../cpp $@
