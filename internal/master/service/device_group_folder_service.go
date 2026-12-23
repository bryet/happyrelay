package service

import (
	"context"
	"strings"
	"time"

	"happyrelay/internal/master/model"

	"gorm.io/gorm"
)

// DeviceGroupFolderItem 设备组文件夹出参实体
type DeviceGroupFolderItem struct {
	ID        uint      `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Name      string    `json:"name"`
	ItemCount int64     `json:"item_count"`
}

// DeviceGroupFolderService 设备组文件夹领域服务接口
type DeviceGroupFolderService interface {
	ListGroupFolders(ctx context.Context) ([]DeviceGroupFolderItem, int64, error)
	SaveGroupFolder(ctx context.Context, id uint, name string) error
	DeleteGroupFolders(ctx context.Context, ids []uint) error
	BindGroupsToFolder(ctx context.Context, folderID uint, itemIDs []uint) error
}

type deviceGroupFolderService struct{}

var DefaultDeviceGroupFolderService DeviceGroupFolderService = &deviceGroupFolderService{}

// ListGroupFolders 获取设备组文件夹列表
func (s *deviceGroupFolderService) ListGroupFolders(ctx context.Context) ([]DeviceGroupFolderItem, int64, error) {
	var folders []model.DeviceGroupFolder
	if err := model.DB.WithContext(ctx).Order("id ASC").Find(&folders).Error; err != nil {
		return nil, 0, err
	}

	folderItems := make([]DeviceGroupFolderItem, 0, len(folders))
	for _, folder := range folders {
		var count int64
		if err := model.DB.WithContext(ctx).Model(&model.DeviceGroupFolderRel{}).Where("folder_id = ?", folder.ID).Count(&count).Error; err != nil {
			return nil, 0, err
		}
		folderItems = append(folderItems, DeviceGroupFolderItem{
			ID:        folder.ID,
			CreatedAt: folder.CreatedAt,
			UpdatedAt: folder.UpdatedAt,
			Name:      folder.Name,
			ItemCount: count,
		})
	}

	var totalGroups int64
	if err := model.DB.WithContext(ctx).Model(&model.DeviceGroup{}).Count(&totalGroups).Error; err != nil {
		return nil, 0, err
	}
	var boundCount int64
	if err := model.DB.WithContext(ctx).Model(&model.DeviceGroupFolderRel{}).Distinct("dg_id").Count(&boundCount).Error; err != nil {
		return nil, 0, err
	}
	unclassifiedCount := totalGroups - boundCount
	if unclassifiedCount < 0 {
		unclassifiedCount = 0
	}
	return folderItems, unclassifiedCount, nil
}

// SaveGroupFolder 创建或更新设备组文件夹
func (s *deviceGroupFolderService) SaveGroupFolder(ctx context.Context, id uint, name string) error {
	folder := model.DeviceGroupFolder{ID: id, Name: strings.TrimSpace(name)}
	return model.DB.WithContext(ctx).Save(&folder).Error
}

// DeleteGroupFolders 批量删除设备组文件夹
func (s *deviceGroupFolderService) DeleteGroupFolders(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	return model.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, id := range ids {
			if err := tx.Delete(&model.DeviceGroupFolder{}, id).Error; err != nil {
				return err
			}
			if err := tx.Where("folder_id = ?", id).Delete(&model.DeviceGroupFolderRel{}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// BindGroupsToFolder 绑定或解绑设备组到文件夹
func (s *deviceGroupFolderService) BindGroupsToFolder(ctx context.Context, folderID uint, itemIDs []uint) error {
	if len(itemIDs) == 0 {
		return nil
	}
	return model.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("dg_id IN ?", itemIDs).Delete(&model.DeviceGroupFolderRel{}).Error; err != nil {
			return err
		}
		if folderID == 0 {
			return nil
		}
		for _, id := range itemIDs {
			if err := tx.Create(&model.DeviceGroupFolderRel{FolderID: folderID, DGID: id}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
