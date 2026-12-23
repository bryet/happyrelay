package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"happyrelay/internal/master/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RuleFolderItem 规则文件夹项 (Station 6)
type RuleFolderItem struct {
	ID        uint      `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UID       int64     `json:"uid"`
	Name      string    `json:"name"`
	ItemCount int64     `json:"item_count"`
}

// CheckForwardFolder 校验文件夹归属与可用性
func CheckForwardFolder(db *gorm.DB, uid int64, folderID uint) error {
	if folderID == 0 {
		return nil
	}
	var folder model.ForwardRuleFolder
	if err := db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("uid = ?", uid).First(&folder, folderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrForwardFolder
		}
		return err
	}
	return nil
}

// InsertForwardRule 插入规则并关联文件夹
func InsertForwardRule(db *gorm.DB, rule *model.ForwardRule, folderID uint) error {
	if folderID == 0 {
		return db.Create(rule).Error
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := CheckForwardFolder(tx, rule.UID, folderID); err != nil {
			return err
		}
		if err := tx.Create(rule).Error; err != nil {
			return err
		}
		return tx.Create(&model.ForwardRuleFolderRel{FolderID: folderID, RuleID: rule.ID}).Error
	})
}

// ListRuleFolders 获取指定用户的规则文件夹列表及未分类计数 (Station 6)
func (s *forwardRuleService) ListRuleFolders(ctx context.Context, user *model.User) ([]RuleFolderItem, int64, error) {
	if user == nil || user.Banned {
		return nil, 0, ErrRuleUnauthorized
	}
	ownerUID := int64(user.ID)
	var folders []model.ForwardRuleFolder
	if err := model.DB.WithContext(ctx).Where("uid = ?", ownerUID).Order("id ASC").Find(&folders).Error; err != nil {
		return nil, 0, err
	}

	folderItems := make([]RuleFolderItem, 0, len(folders))
	for _, f := range folders {
		var cnt int64
		model.DB.WithContext(ctx).Table("forward_rule_folder_rels").
			Joins("JOIN forward_rules ON forward_rules.id = forward_rule_folder_rels.rule_id").
			Where("forward_rule_folder_rels.folder_id = ? AND forward_rules.uid = ?", f.ID, ownerUID).
			Count(&cnt)

		folderItems = append(folderItems, RuleFolderItem{
			ID:        f.ID,
			CreatedAt: f.CreatedAt,
			UpdatedAt: f.UpdatedAt,
			UID:       f.UID,
			Name:      f.Name,
			ItemCount: cnt,
		})
	}

	var totalRules int64
	model.DB.WithContext(ctx).Model(&model.ForwardRule{}).Where("uid = ?", ownerUID).Count(&totalRules)

	var boundCount int64
	model.DB.WithContext(ctx).Table("forward_rule_folder_rels").
		Joins("JOIN forward_rules ON forward_rules.id = forward_rule_folder_rels.rule_id").
		Where("forward_rules.uid = ?", ownerUID).
		Distinct("forward_rule_folder_rels.rule_id").
		Count(&boundCount)

	unclassifiedCount := totalRules - boundCount
	if unclassifiedCount < 0 {
		unclassifiedCount = 0
	}

	return folderItems, unclassifiedCount, nil
}

// SaveRuleFolder 创建或保存规则分组文件夹 (Station 6)
func (s *forwardRuleService) SaveRuleFolder(ctx context.Context, user *model.User, id uint, name string) error {
	if user == nil || user.Banned {
		return ErrRuleUnauthorized
	}
	ownerUID := int64(user.ID)
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("分组名称不能为空")
	}

	if id > 0 {
		var existing model.ForwardRuleFolder
		if err := model.DB.WithContext(ctx).First(&existing, id).Error; err == nil {
			if existing.UID == ownerUID {
				existing.Name = name
				return model.DB.WithContext(ctx).Save(&existing).Error
			}
		}
	} else {
		folder := model.ForwardRuleFolder{
			UID:  ownerUID,
			Name: name,
		}
		return model.DB.WithContext(ctx).Create(&folder).Error
	}
	return nil
}

// DeleteRuleFolders 批量删除规则文件夹 (Station 6)
func (s *forwardRuleService) DeleteRuleFolders(ctx context.Context, user *model.User, ids []uint) error {
	if user == nil || user.Banned {
		return ErrRuleUnauthorized
	}
	ownerUID := int64(user.ID)
	if len(ids) == 0 {
		return errors.New("请先选择要删除的分组")
	}

	for _, id := range ids {
		var folder model.ForwardRuleFolder
		if err := model.DB.WithContext(ctx).First(&folder, id).Error; err == nil {
			if folder.UID == ownerUID {
				model.DB.WithContext(ctx).Delete(&folder)
				model.DB.WithContext(ctx).Where("folder_id = ?", id).Delete(&model.ForwardRuleFolderRel{})
			}
		}
	}
	return nil
}

// BindRulesToFolder 绑定规则至文件夹 (Station 6)
func (s *forwardRuleService) BindRulesToFolder(ctx context.Context, user *model.User, folderID uint, itemIDs []uint) error {
	if user == nil || user.Banned {
		return ErrRuleUnauthorized
	}
	ownerUID := int64(user.ID)
	return model.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := CheckForwardFolder(tx, ownerUID, folderID); err != nil {
			return err
		}
		var validRules []model.ForwardRule
		query := tx.Where("id IN ?", itemIDs)
		query = query.Where("uid = ?", ownerUID)
		if err := query.Find(&validRules).Error; err != nil {
			return err
		}
		if len(validRules) == 0 {
			return nil
		}
		ids := make([]uint, 0, len(validRules))
		for _, rule := range validRules {
			ids = append(ids, rule.ID)
		}
		if err := tx.Where("rule_id IN ?", ids).Delete(&model.ForwardRuleFolderRel{}).Error; err != nil {
			return err
		}
		if folderID == 0 {
			return nil
		}
		relations := make([]model.ForwardRuleFolderRel, 0, len(ids))
		for _, id := range ids {
			relations = append(relations, model.ForwardRuleFolderRel{FolderID: folderID, RuleID: id})
		}
		return tx.Create(&relations).Error
	})
}
