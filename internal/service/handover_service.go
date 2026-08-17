package service

import (
    "context"
    "errors"
    "time"

    "cryotransfer/internal/domain/entity"
    "cryotransfer/internal/domain/rules"
    "cryotransfer/internal/repository"
)

type HandoverService struct {
    repos *repository.Repositories
}

func NewHandoverService(repos *repository.Repositories) *HandoverService {
    return &HandoverService{repos: repos}
}

func (s *HandoverService) CreateHandover(ctx context.Context, sheetNo string, transportBoxID int64, from, to string) (*entity.HandoverSheet, error) {
    if sheetNo == "" || transportBoxID <= 0 || from == "" || to == "" {
        return nil, errors.New("invalid handover data")
    }
    tb, err := s.repos.TransportBox.GetByID(ctx, transportBoxID)
    if err != nil {
        return nil, err
    }
    if tb == nil {
        return nil, errors.New("transport box not found")
    }
    // 已交付（或处于后续/终态）的转运箱禁止再创建交接单。
    if err := rules.EnsureTransportBoxCanHandover(tb.Status); err != nil {
        return nil, err
    }
    hs := &entity.HandoverSheet{
        SheetNo:        sheetNo,
        TransportBoxID: transportBoxID,
        FromParty:      from,
        ToParty:        to,
        Status:         entity.HandoverDraft,
        CreatedAt:      time.Now(),
    }
    id, err := s.repos.Handover.Create(ctx, hs)
    if err != nil {
        return nil, err
    }
    hs.ID = id
    return hs, nil
}

func (s *HandoverService) ConfirmHandover(ctx context.Context, sheetID int64, fromSig, toSig string) error {
    hs, err := s.repos.Handover.GetByID(ctx, sheetID)
    if err != nil {
        return err
    }
    if hs.Status != entity.HandoverDraft && hs.Status != entity.HandoverPending {
        return errors.New("handover not in confirmable state")
    }
    if err := rules.EnsureBothPartiesConfirmed(fromSig, toSig); err != nil {
        return err
    }
    now := time.Now()
    return s.repos.Handover.Confirm(ctx, sheetID, fromSig, toSig, now)
}

func (s *HandoverService) GetHandover(ctx context.Context, id int64) (*entity.HandoverSheet, error) {
    return s.repos.Handover.GetByID(ctx, id)
}
