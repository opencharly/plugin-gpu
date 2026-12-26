package gpu

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestACardIsAVendorsAndStatesItsMemory(t *testing.T) {
	entry := map[string]bool{
		`{}`: true, `{"memory":"8G"}`: true,
		`{"memory":"lots"}`: false, `{"vendor":"nvidia"}`: false,
	}
	plugintest.Schema(t, map[string]map[string]bool{
		"#GpuType.key":   {`"nvidia"`: true, `"amd"`: true, `"intel"`: true, `"matrox"`: false, `"nvidia.com/gpu"`: false},
		"#GpuType.need":  entry,
		"#GpuType.use":   entry,
		"#GpuType.lease": {`true`: true, `false`: false},
	})
}
