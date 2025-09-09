package ledger

import (
	"context"
	"github.com/jinzhu/copier"
	"log"
	"monitor/config"
	"monitor/internal/client"
	"monitor/internal/types"
	"strings"
)

const (
	Model         KeyModel = "model"
	Scene         KeyModel = "scene"
	CallModelName KeyModel = "callmodelname"
)

type SceneLedger struct {
	client *client.DCEClient
}
type KeyModel string

func NewSceneLedger(ctx context.Context) *SceneLedger {
	c := config.GetGrafanaQueryConfig()
	client := client.NewDCEClient(ctx, c.ClusterBaseURL, c.InsecureSkipVerify)
	return &SceneLedger{
		client: client,
	}
}

// 传参为"scene" key为token 传参为“model”key为model 传参为“callmodelname”key为模型描述。
func (s *SceneLedger) GetSceneInfoMap(key KeyModel) (map[string]types.SceneInfoItem, error) {
	scenarioUrl := config.GetServerConfig().ScenarioUrl
	//url := "/apis/scenario.management.io/v1/workspaces/2/tokens/list"
	infosResp, err := s.client.GetSceneManageInfo(scenarioUrl)
	if err != nil {
		return nil, err
	}
	if err != nil {
		log.Println(err)
		return nil, err
	}

	SceneMap := make(map[string]types.SceneInfoItem, 0)
	for i := range infosResp {
		var data types.SceneInfoItem
		err := copier.Copy(&data, infosResp[i])
		if err != nil {
			return nil, err
		}
		token := infosResp[i].Token
		if key == Scene {
			SceneMap[token] = data
		}
		//仅获取模型对应的模型描述
		modelName := infosResp[i].ModelName
		if key == CallModelName {
			data.CallModelName = strings.ToLower(data.CallModelName)
			SceneMap[modelName] = data
		}
	}

	return SceneMap, nil
}
