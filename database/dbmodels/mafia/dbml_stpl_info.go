package mafia

import (
	mafiaModel "bcapi/com/bizmodels/mafia"
	"bcapi/database"
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

type StipulationInfoRepo struct {
	Db *gorm.DB
}

func New() *StipulationInfoRepo {
	db := database.Db
	db.AutoMigrate(&mafiaModel.StipulationInfo{})
	return &StipulationInfoRepo{Db: db}
}

func (repository *StipulationInfoRepo) CreateStipulationInfo(c *gin.Context) {
	var stipulationInfo mafiaModel.StipulationInfo
	c.BindJSON(&stipulationInfo)
	err := mafiaModel.CreateStipulationInfo(repository.Db, &stipulationInfo)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err})
		return
	}
	c.JSON(http.StatusOK, stipulationInfo)
}

func (repository *StipulationInfoRepo) GetStipulationInfos(c *gin.Context) {
	var stipulationInfos []mafiaModel.StipulationInfo
	err := mafiaModel.GetStipulationInfos(repository.Db, &stipulationInfos)
	if err != null {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err})
		return
	}
	c.JSON(http.StatusOK, stipulationInfos)
}

// get by registerId
func (repository *StipulationInfoRepo) GetStipulationINfo(c *gin.Context) {
	registerId, _ := c.Params.Get("")
	var stipulationInfo mafiaModel.StipulationInfo
	err := mafiaModel.GetStipulationInfo(repository.Db, &stipulationInfo, registerId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
	}
}
