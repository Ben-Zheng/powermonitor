package gpu

import (
	"monitor/internal/types"
	"reflect"
	"sort"
	"testing"
)

func TestMergeModelNodeViews(t *testing.T) {
	tests := []struct {
		name     string
		input    []types.ModelNodeViewDetails
		expected []types.ModelNodeViewDetails
	}{
		{
			name: "基本合并测试",
			input: []types.ModelNodeViewDetails{
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 2, Pvalue: 0.5},
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 3, Pvalue: 0.7},
				{Label_llm_model: "ModelB", Resource: "GPU2", Core: 4, Pvalue: 1.2},
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 1, Pvalue: 0.3},
			},
			expected: []types.ModelNodeViewDetails{
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 6, Pvalue: 1.5},
				{Label_llm_model: "ModelB", Resource: "GPU2", Core: 4, Pvalue: 1.2},
			},
		},
		{
			name: "无重复项测试",
			input: []types.ModelNodeViewDetails{
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 2, Pvalue: 0.5},
				{Label_llm_model: "ModelB", Resource: "GPU2", Core: 4, Pvalue: 1.2},
				{Label_llm_model: "ModelC", Resource: "GPU3", Core: 1, Pvalue: 0.8},
			},
			expected: []types.ModelNodeViewDetails{
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 2, Pvalue: 0.5},
				{Label_llm_model: "ModelB", Resource: "GPU2", Core: 4, Pvalue: 1.2},
				{Label_llm_model: "ModelC", Resource: "GPU3", Core: 1, Pvalue: 0.8},
			},
		},
		{
			name:     "空切片测试",
			input:    []types.ModelNodeViewDetails{},
			expected: []types.ModelNodeViewDetails{},
		},
		{
			name: "不同资源相同模型测试",
			input: []types.ModelNodeViewDetails{
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 2, Pvalue: 0.5},
				{Label_llm_model: "ModelA", Resource: "GPU2", Core: 3, Pvalue: 0.7},
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 1, Pvalue: 0.3},
			},
			expected: []types.ModelNodeViewDetails{
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 3, Pvalue: 0.8},
				{Label_llm_model: "ModelA", Resource: "GPU2", Core: 3, Pvalue: 0.7},
			},
		},
		{
			name: "浮点数精度测试",
			input: []types.ModelNodeViewDetails{
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 1, Pvalue: 0.1},
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 1, Pvalue: 0.2},
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 1, Pvalue: 0.3},
			},
			expected: []types.ModelNodeViewDetails{
				{Label_llm_model: "ModelA", Resource: "GPU1", Core: 3, Pvalue: 0.6},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mergeModelNodeViews(tt.input)

			// 由于 map 遍历顺序不确定，需要对结果排序以便比较
			sort.Slice(got, func(i, j int) bool {
				if got[i].Label_llm_model != got[j].Label_llm_model {
					return got[i].Label_llm_model < got[j].Label_llm_model
				}
				return got[i].Resource < got[j].Resource
			})

			sort.Slice(tt.expected, func(i, j int) bool {
				if tt.expected[i].Label_llm_model != tt.expected[j].Label_llm_model {
					return tt.expected[i].Label_llm_model < tt.expected[j].Label_llm_model
				}
				return tt.expected[i].Resource < tt.expected[j].Resource
			})

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("mergeModelNodeViews() = %v, want %v", got, tt.expected)
			}
		})
	}
}
