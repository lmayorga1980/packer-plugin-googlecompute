package googlecompute

import (
	"github.com/hashicorp/packer-plugin-googlecompute/lib/common"
	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packerbuilderdata"
)

type BuildInfoTemplate struct {
	BuildRegion     string
	SourceImageName string
	//SourceImageCreationDate string
}

func extractBuildInfo(region string, state multistep.StateBag, generatedData *packerbuilderdata.GeneratedData) *BuildInfoTemplate {
	rawSourceImage, hasSourceImage := state.GetOk("image")
	if !hasSourceImage {
		return &BuildInfoTemplate{
			BuildRegion: region,
		}
	}

	sourceImage := rawSourceImage.(*common.Image)

	buildInfoTemplate := &BuildInfoTemplate{
		BuildRegion:     region,
		SourceImageName: sourceImage.Name,
	}

	generatedData.Put("BuildRegion", buildInfoTemplate.BuildRegion)
	generatedData.Put("SourceImageName", buildInfoTemplate.SourceImageName)

	return buildInfoTemplate

}
