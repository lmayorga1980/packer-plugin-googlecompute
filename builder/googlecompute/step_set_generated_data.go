// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googlecompute

import (
	"context"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packerbuilderdata"
)

// StepCreateInstance represents a Packer build step that creates GCE instances.
type StepSetGeneratedData struct {
	Debug         bool
	GeneratedData *packerbuilderdata.GeneratedData
}

// Run executes the Packer build step that creates a GCE instance.
func (s *StepSetGeneratedData) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	c := state.Get("config").(*Config)
	extractBuildInfo(c.Region, state, s.GeneratedData)

	return multistep.ActionContinue

}

func (s *StepSetGeneratedData) Cleanup(state multistep.StateBag) {
	//No cleanup
}
