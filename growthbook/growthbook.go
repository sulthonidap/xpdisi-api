package growthbook

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"

	log "xpdisi.id/api/log"

	"github.com/growthbook/growthbook-golang"
)

var GBFeatures growthbook.FeatureMap

type GrowthBookResp struct {
	Features json.RawMessage
	Status   int
}

func NewGrowthBook(features growthbook.FeatureMap, attributeID string) *growthbook.GrowthBook {
	context := growthbook.NewContext().
		WithFeatures(features).
		WithAttributes(growthbook.Attributes{"id": attributeID})
	return growthbook.New(context)
}

func GetGrowthbookFeatures() (growthbook.FeatureMap, error) {
	growthbookURL := os.Getenv("GROWTHBOOK_API_URL")
	resp, err := http.Get(growthbookURL)
	if err != nil {
		log.Error(err)
		return nil, nil
	}
	if resp == nil {
		log.Error(errors.New("growthbook nil resp"))
		return nil, nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(err)
		return nil, err
	}

	var gbResp GrowthBookResp
	err = json.Unmarshal(body, &gbResp)
	if err != nil {
		log.Error(err)
		return nil, err
	}
	isDebug, _ := strconv.ParseBool(os.Getenv("DEBUG"))
	if isDebug {
		featuresJson, _ := json.Marshal(gbResp)
		log.Info(string(featuresJson))
	}
	return growthbook.ParseFeatureMap(gbResp.Features), nil

}
