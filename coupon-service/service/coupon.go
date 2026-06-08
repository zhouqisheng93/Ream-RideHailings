package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"taxi25k/common/config"
	"taxi25k/common/models"
	couponPb "taxi25k/common/proto/coupon"
	"taxi25k/coupon-service/dao"
	"time"

	"gorm.io/gorm"
)

type Server struct {
	couponPb.UnimplementedCouponServiceServer
	couponDAO *dao.CouponDAO
}

func (s *Server) GetCouponDAO() *dao.CouponDAO {
	if s.couponDAO == nil {
		s.couponDAO = dao.NewCouponDAO(config.DB)
	}

	return s.couponDAO
}

func (s *Server) CouponAdd(_ context.Context, in *couponPb.CouponAddReq) (*couponPb.CouponAddResp, error) {
	if in == nil || in.TimeLocationRule == nil {
		return nil, fmt.Errorf("优惠卷参数不能为空")
	}
	if in.Name == "" {
		return nil, fmt.Errorf("优惠卷名称不能为空")
	}
	if in.IssueCount < 0 {
		return nil, fmt.Errorf("优惠卷发行数量不能小于0")
	}

	timeRanges := make([]models.TimeRange, 0, len(in.TimeLocationRule.TimeRanges))
	for _, tr := range in.TimeLocationRule.TimeRanges {
		timeRanges = append(timeRanges, models.TimeRange{
			Start: tr.Start,
			End:   tr.End,
		})
	}

	timeLocation := models.TimeLocation{
		Name:      in.Name,
		Type:      int(in.Type),
		Value:     in.Value,
		MinAmount: in.MinAmount,
		TimeLocationRule: models.TimeLocationRule{
			Cities:     in.TimeLocationRule.Cities,
			Areas:      in.TimeLocationRule.Areas,
			TimeRanges: timeRanges,
			CarTypes:   in.TimeLocationRule.CarTypes,
		},
		IssueCount:  int(in.IssueCount),
		IssuedCount: 0,
		Status:      int(in.Status),
	}

	if err := s.GetCouponDAO().AddCoupon(&timeLocation); err != nil {
		return nil, fmt.Errorf("优惠卷添加失败: %v", err)
	}

	return &couponPb.CouponAddResp{
		Message: "优惠卷添加成功",
	}, nil
}

func (s *Server) CouponIssue(_ context.Context, in *couponPb.CouponIssueReq) (*couponPb.CouponIssueResp, error) {
	if in == nil || in.UserId <= 0 || in.TimeLocationId <= 0 {
		return nil, fmt.Errorf("用户或优惠卷不合法")
	}
	if err := s.GetCouponDAO().FirstUser(in.UserId); err != nil {
		return nil, fmt.Errorf("用户查询失败: %v", err)
	}

	timeLocation, err := s.GetCouponDAO().GetTimeLocationByID(in.TimeLocationId)
	if err != nil {
		return nil, fmt.Errorf("优惠卷查询失败: %v", err)
	}
	if timeLocation.Status == 3 || timeLocation.Status == 4 {
		return nil, fmt.Errorf("优惠券不可发放")
	}

	expireTime, err := time.Parse(time.DateTime, in.ExpireTime)
	if err != nil {
		return nil, fmt.Errorf("时间格式解析失败: %v", err)
	}

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		if timeLocation.IssueCount > 0 {
			res := tx.Model(&models.TimeLocation{}).
				Where("id = ? AND (issue_count = 0 OR issued_count < issue_count)", in.TimeLocationId).
				UpdateColumn("issued_count", gorm.Expr("issued_count + ?", 1))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return fmt.Errorf("优惠券库存不足")
			}
		}

		couponRecord := models.CouponRecord{
			UserID:         int(in.UserId),
			TimeLocationID: int(in.TimeLocationId),
			Status:         models.CouponRecordStatusAvailable,
			ObtainTime:     time.Now(),
			ExpireTime:     expireTime,
			SourceType:     int(in.SourceType),
		}
		return couponRecord.AddCouponRecord(tx)
	})
	if err != nil {
		return nil, fmt.Errorf("优惠卷发放失败: %v", err)
	}

	return &couponPb.CouponIssueResp{
		Message: fmt.Sprintf("已将优惠卷[%d]发放给用户[%d]", in.TimeLocationId, in.UserId),
	}, nil
}

func (s *Server) CouponValidate(_ context.Context, in *couponPb.CouponValidateReq) (*couponPb.CouponValidateResp, error) {
	if in == nil {
		return nil, fmt.Errorf("优惠券校验参数不能为空")
	}
	log.Printf("[CouponValidate] 用户[%d]校验优惠券[%d], 订单金额[%.2f], 起点[%s], 终点[%s], 车型[%s]",
		in.UserId, in.CouponRecordId, in.OrderAmount, in.StartCity, in.EndCity, in.CarType)

	if in.UserId <= 0 {
		log.Printf("[CouponValidate] 用户ID不合法: %d", in.UserId)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        "用户ID不合法",
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
		}, nil
	}
	if in.CouponRecordId <= 0 {
		log.Printf("[CouponValidate] 优惠券记录ID不合法: %d", in.CouponRecordId)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        "优惠券记录ID不合法",
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
		}, nil
	}

	record, err := s.GetCouponDAO().GetCouponRecordByUserAndID(in.UserId, in.CouponRecordId)
	if err != nil {
		log.Printf("[CouponValidate] 优惠券不存在: userId=%d, recordId=%d, err=%v", in.UserId, in.CouponRecordId, err)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        "优惠券不存在",
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
		}, nil
	}

	if record.Status != models.CouponRecordStatusAvailable {
		msg := "优惠券状态异常"
		if record.Status == models.CouponRecordStatusUsed {
			msg = "优惠券已使用"
		} else if record.Status == models.CouponRecordStatusExpired {
			msg = "优惠券已过期"
		} else if record.Status == models.CouponRecordStatusLocked {
			msg = "优惠券已被订单锁定"
		}
		log.Printf("[CouponValidate] 优惠券状态校验失败: recordId=%d, status=%d, msg=%s", record.ID, record.Status, msg)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        msg,
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
		}, nil
	}

	now := time.Now()
	if record.ExpireTime.Before(now) {
		log.Printf("[CouponValidate] 优惠券已过期: recordId=%d, expireTime=%v", record.ID, record.ExpireTime)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        "优惠券已过期",
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
		}, nil
	}

	timeLocation, err := s.GetCouponDAO().GetTimeLocationByID(int64(record.TimeLocationID))
	if err != nil {
		log.Printf("[CouponValidate] 优惠券模板不存在: timeLocationId=%d, err=%v", record.TimeLocationID, err)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        "优惠券模板不存在",
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
		}, nil
	}

	if in.OrderAmount < timeLocation.MinAmount {
		log.Printf("[CouponValidate] 订单金额未达门槛: orderAmount=%.2f, minAmount=%.2f", in.OrderAmount, timeLocation.MinAmount)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        fmt.Sprintf("订单金额未达到最低消费门槛%.2f元", timeLocation.MinAmount),
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
			CouponType:     int32(timeLocation.Type),
			CouponName:     timeLocation.Name,
		}, nil
	}

	if !ValidateCity(timeLocation.TimeLocationRule.Cities, in.StartCity, in.EndCity) {
		log.Printf("[CouponValidate] 城市校验失败: cities=%v, startCity=%s, endCity=%s",
			timeLocation.TimeLocationRule.Cities, in.StartCity, in.EndCity)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        "当前不在适用城市范围内",
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
			CouponType:     int32(timeLocation.Type),
			CouponName:     timeLocation.Name,
		}, nil
	}

	if !ValidateArea(timeLocation.TimeLocationRule.Areas, in.StartArea, in.EndArea) {
		log.Printf("[CouponValidate] 区域校验失败: areas=%v, startArea=%s, endArea=%s",
			timeLocation.TimeLocationRule.Areas, in.StartArea, in.EndArea)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        "当前不在适用区域范围内",
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
			CouponType:     int32(timeLocation.Type),
			CouponName:     timeLocation.Name,
		}, nil
	}

	if !ValidateTimeRange(timeLocation.TimeLocationRule.TimeRanges) {
		log.Printf("[CouponValidate] 时间段校验失败: timeRanges=%v", timeLocation.TimeLocationRule.TimeRanges)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        "当前不在适用时间段内",
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
			CouponType:     int32(timeLocation.Type),
			CouponName:     timeLocation.Name,
		}, nil
	}

	if !ValidateCarType(timeLocation.TimeLocationRule.CarTypes, in.CarType) {
		log.Printf("[CouponValidate] 车型校验失败: carTypes=%v, carType=%s",
			timeLocation.TimeLocationRule.CarTypes, in.CarType)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        "当前车型不在适用范围内",
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
			CouponType:     int32(timeLocation.Type),
			CouponName:     timeLocation.Name,
		}, nil
	}

	calculator, err := GetDiscountCalculator(timeLocation.Type)
	if err != nil {
		log.Printf("[CouponValidate] 未知的优惠券类型: type=%d", timeLocation.Type)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        "未知的优惠券类型",
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
			CouponType:     int32(timeLocation.Type),
			CouponName:     timeLocation.Name,
		}, nil
	}

	discountAmount, finalAmount, err := calculator.Calculate(in.OrderAmount, timeLocation.Value)
	if err != nil {
		log.Printf("[CouponValidate] 计算失败: type=%d, value=%.2f, err=%v", timeLocation.Type, timeLocation.Value, err)
		return &couponPb.CouponValidateResp{
			Available:      false,
			Message:        err.Error(),
			OriginalAmount: in.OrderAmount,
			DiscountAmount: 0,
			FinalAmount:    in.OrderAmount,
			CouponType:     int32(timeLocation.Type),
			CouponName:     timeLocation.Name,
		}, nil
	}

	log.Printf("[CouponValidate] 优惠券校验成功: recordId=%d, couponType=%d, original=%.2f, discount=%.2f, final=%.2f",
		record.ID, timeLocation.Type, in.OrderAmount, discountAmount, finalAmount)

	return &couponPb.CouponValidateResp{
		Available:      true,
		Message:        "优惠券可用",
		OriginalAmount: in.OrderAmount,
		DiscountAmount: discountAmount,
		FinalAmount:    finalAmount,
		CouponType:     int32(timeLocation.Type),
		CouponName:     timeLocation.Name,
	}, nil
}

func (s *Server) CouponDisplay(_ context.Context, in *couponPb.CouponDisplayReq) (*couponPb.CouponDisplayResp, error) {
	if in == nil || in.UserId <= 0 {
		return nil, fmt.Errorf("用户ID不合法")
	}
	CouponRecord := models.CouponRecord{}
	data := CouponRecord.FindCouponRecord(config.DB, in)
	item := make([]*couponPb.CouponDisplayData, 0, len(data))

	for _, v := range data {
		var rule models.TimeLocationRule
		if v.TimeLocationRule != "" {
			err := json.Unmarshal([]byte(v.TimeLocationRule), &rule)
			if err != nil {
				var rules []models.TimeLocationRule
				err2 := json.Unmarshal([]byte(v.TimeLocationRule), &rules)
				if err2 != nil {
					log.Printf("JSON解析失败: %v, 原始值: [%s]", err, v.TimeLocationRule)
					rule = models.TimeLocationRule{}
				} else {
					log.Printf("解析为数组成功，长度: %d", len(rules))
					if len(rules) > 0 {
						rule = rules[0]
					}
				}
			}
		}

		switch v.SourceType {
		case "1":
			v.SourceType = "注册赠送"
		case "2":
			v.SourceType = "活动领取"
		case "3":
			v.SourceType = "管理员发放"
		case "4":
			v.SourceType = "推荐奖励"
		default:
			v.SourceType = ""
		}

		// 将时间范围转换为 protobuf 格式
		timeRanges := make([]*couponPb.TimeRange, 0, len(rule.TimeRanges))
		for _, tr := range rule.TimeRanges {
			timeRanges = append(timeRanges, &couponPb.TimeRange{
				Start: tr.Start,
				End:   tr.End,
			})
		}

		item = append(item, &couponPb.CouponDisplayData{
			ObtainTime: v.ObtainTime,
			ExpireTime: v.ExpireTime,
			SourceType: v.SourceType,
			Name:       v.Name,
			Value:      v.Value,
			MinAmount:  v.MinAmount,
			Areas:      rule.Areas,
			Cities:     rule.Cities,
			CarTypes:   rule.CarTypes,
			TimeRanges: timeRanges,
		})
	}

	return &couponPb.CouponDisplayResp{
		Data: item,
	}, nil
}

func (s *Server) CouponCollection(_ context.Context, in *couponPb.CouponCollectionReq) (*couponPb.CouponCollectionResp, error) {
	if in == nil || in.UserId <= 0 || in.TimeLocationId <= 0 {
		return nil, fmt.Errorf("用户或优惠券不合法")
	}
	uid := int(in.UserId)
	tid := int(in.TimeLocationId)

	if err := s.GetCouponDAO().FirstUser(in.UserId); err != nil {
		return nil, fmt.Errorf("用户查询失败: %v", err)
	}

	var timeLocation models.TimeLocation
	if err := timeLocation.FirstTimeLocation(config.DB, tid); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("优惠券不存在")
		}
		return nil, fmt.Errorf("优惠券查询失败: %v", err)
	}

	var col models.CouponCollection
	err := col.FirstCouponCollection(config.DB, uid, tid)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		col = models.CouponCollection{
			UserID:         uid,
			TimeLocationID: tid,
			CollectionType: models.CollectionCollected,
		}
		if err = col.AddCouponCollection(config.DB); err != nil {
			return nil, fmt.Errorf("优惠券收藏失败: %v", err)
		}
		return &couponPb.CouponCollectionResp{Message: "优惠券收藏成功"}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("优惠券收藏查询失败: %v", err)
	}

	var nextType int
	var message string
	switch col.CollectionType {
	case models.CollectionCollected:
		nextType, message = models.CollectionUncollected, "优惠券已取消收藏"
	case models.CollectionUncollected:
		nextType, message = models.CollectionCollected, "优惠券收藏成功"
	default:
		return nil, fmt.Errorf("无效的收藏状态: %d", col.CollectionType)
	}

	col.CollectionType = nextType
	if err = col.UpdateCollectionType(config.DB); err != nil {
		return nil, fmt.Errorf("优惠券收藏更新失败: %v", err)
	}
	return &couponPb.CouponCollectionResp{Message: message}, nil
}

func (s *Server) CouponSharing(_ context.Context, in *couponPb.CouponSharingReq) (*couponPb.CouponSharingResp, error) {
	if in == nil || in.UserId <= 0 || in.TimeLocationId <= 0 || in.RecipientId <= 0 {
		return nil, fmt.Errorf("用户或优惠券不合法")
	}
	uid := int(in.UserId)
	tid := int(in.TimeLocationId)
	rid := int(in.RecipientId)
	if uid == rid {
		return nil, fmt.Errorf("不能分享给自己")
	}

	if err := s.GetCouponDAO().FirstUser(in.UserId); err != nil {
		return nil, fmt.Errorf("用户查询失败: %v", err)
	}

	if err := s.GetCouponDAO().FirstUser(in.RecipientId); err != nil {
		return nil, fmt.Errorf("接收者查询失败: %v", err)
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var couponRecordModel models.CouponRecord
		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where("user_id = ? AND time_location_id = ? AND status = ?", uid, tid, models.CouponRecordStatusAvailable).
			First(&couponRecordModel).Error; err != nil {
			return fmt.Errorf("优惠卷查询失败: %v", err)
		}
		if couponRecordModel.ExpireTime.Before(time.Now()) {
			return fmt.Errorf("优惠卷已过期")
		}

		sharing := models.CouponSharing{
			UserId:         uid,
			TimeLocationId: tid,
			RecipientId:    rid,
			Remark:         in.Remark,
		}

		if err := sharing.AddCouponSharing(tx); err != nil {
			return fmt.Errorf("优惠卷分享失败: %v", err)
		}

		couponRecord := models.CouponRecord{
			UserID:         rid,
			TimeLocationID: tid,
			Status:         models.CouponRecordStatusAvailable,
			ObtainTime:     time.Now(),
			ExpireTime:     couponRecordModel.ExpireTime,
			SourceType:     models.CouponSourceReward,
		}

		if err := couponRecord.AddCouponRecord(tx); err != nil {
			return fmt.Errorf("优惠卷分享添加失败: %v", err)
		}

		ok, err := couponRecordModel.UpdateStatusCAS(tx, models.CouponRecordStatusAvailable, models.CouponRecordStatusUsed, nil)
		if err != nil {
			return fmt.Errorf("优惠卷分享更新失败: %v", err)
		}
		if !ok {
			return fmt.Errorf("优惠卷状态已变化")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &couponPb.CouponSharingResp{Message: "优惠券分享成功"}, nil
}
