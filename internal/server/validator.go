// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package server

type MetadataVersionConfigValidator struct {
    cfg *Config
}

func (v *MetadataVersionConfigValidator) OnUpdate(delta *MetadataDelta) {
    // Validate version
}