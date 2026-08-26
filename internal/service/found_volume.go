package service

import (
	"cvs/internal/models"
	"strconv"
	"sync"

	cmap "github.com/orcaman/concurrent-map/v2"
)

// FoundVolume manages storage and detection of trading volumes for users
type FoundVolume struct {
	mu      sync.Mutex
	volumes cmap.ConcurrentMap[string, cmap.ConcurrentMap[string, models.FoundVolume]]
}

// NewFoundVolume creates a new FoundVolume instance with an initialized volumes map
func NewFoundVolume() *FoundVolume {
	return &FoundVolume{
		volumes: cmap.New[cmap.ConcurrentMap[string, models.FoundVolume]](),
	}
}

// UpsertFoundVolume adds or updates a found volume record for a user
func (fv *FoundVolume) UpsertFoundVolume(userPairData models.UserSettings, foundVolume models.FoundVolume) {
	fv.mu.Lock()
	defer fv.mu.Unlock()

	userID := strconv.Itoa(userPairData.UserID)
	foundVolumeUniqueKey := foundVolume.Pair + "/" + foundVolume.Exchange + "/" + foundVolume.Side

	userVolumes, ok := fv.volumes.Get(userID)
	if !ok {
		foundVolumesMap := cmap.New[models.FoundVolume]()
		foundVolumesMap.Set(foundVolumeUniqueKey, foundVolume)
		fv.volumes.Set(userID, foundVolumesMap)
		return
	}

	if foundVolume.Price != 0 {
		userVolumes.Set(foundVolumeUniqueKey, foundVolume)
	} else {
		userVolumes.Remove(foundVolumeUniqueKey)
	}
	fv.volumes.Set(userID, userVolumes)
}

// DeleteFoundVolume removes volume records (asks and bids) for the specified user pair
func (fv *FoundVolume) DeleteFoundVolume(userId int, pairName, exchangeName string) {
	fv.mu.Lock()
	defer fv.mu.Unlock()

	userID := strconv.Itoa(userId)
	uniqueKey := pairName + "/" + exchangeName + "/"

	userVolumes, exists := fv.volumes.Get(userID)
	if !exists {
		return
	}

	userVolumes.Remove(uniqueKey + "asks")
	userVolumes.Remove(uniqueKey + "bids")
}

// All returns all found volumes for the specified user
func (fv *FoundVolume) All(userID int) ([]models.FoundVolume, error) {
	fv.mu.Lock()
	defer fv.mu.Unlock()

	var foundVolumesSlice []models.FoundVolume
	userIDStr := strconv.Itoa(userID)

	userVolumesMap, exists := fv.volumes.Get(userIDStr)
	if !exists {
		return []models.FoundVolume{}, nil
	}

	for currentFoundVolume := range userVolumesMap.IterBuffered() {
		foundVolumesSlice = append(foundVolumesSlice, currentFoundVolume.Val)
	}

	return foundVolumesSlice, nil
}
