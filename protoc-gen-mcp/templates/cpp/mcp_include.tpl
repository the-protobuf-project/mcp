{{- /* Copyright 2026 The Protobuf Project authors.
       SPDX-License-Identifier: Apache-2.0 */ -}}
{{ .Header }}
// Include this from your C++ main to call MCP lifecycle functions.

#pragma once

#include "rust/cxx.h"
#include "{{ .CrateName }}/lib.rs.h"
