package service

import (
    "context"
    "database/sql"
    "encoding/json"
    "errors"
    "fmt"
    "time"

    "cryotransfer/internal/domain/entity"
    "cryotransfer/internal/domain/status"
    "cryotransfer/internal/repository"
    "cryotransfer/internal/repository/sqlite"
)

type TransportService struct {
    repos *repository.Repositories
    db    *sql.DB
}

func NewTransportService(repos *repository.Repositories, db *sql.DB) *TransportService {
    return &TransportService{repos: repos, db: db}
}

func (s *TransportService) CreateTransportBox(ctx context.Context, barcode, routePlan string, plannedDuration int, boxIDs []int64) (*entity.TransportBox, error) {
    if barcode == "" || routePlan == "" || plannedDuration <= 0 {
        return nil, errors.New("invalid transport box data")
    }
    if len(boxIDs) == 0 {
        return nil, errors.New("at least one box required")
    }

    for _, bid := range boxIDs {
        box, err := s.repos.Box.GetByID(ctx, bid)
        if err != nil {
            return nil, err
        }
        if box == nil {
            return nil, fmt.Errorf("box %d not found", bid)
        }
    }

    boxIDsJSON, err := json.Marshal(boxIDs)
    if err != nil {
        return nil, err
    }
    tb := &entity.TransportBox{
        Barcode:            barcode,
        Status:             entity.TransportPlanned,
        RoutePlan:          routePlan,
        PlannedDurationMin: plannedDuration,
        CurrentNodeIndex:   0,
        BoxIDs:             boxIDs,
        CreatedAt:          time.Now(),
        UpdatedAt:          time.Now(),
    }

    var transportID int64
    err = sqlite.WithTransaction(ctx, s.db, func(tx *sql.Tx) error {
        res, err := tx.ExecContext(ctx, `INSERT INTO transport_boxes (barcode, status, route_plan, planned_duration_min, scheduled_start, actual_start, actual_end, current_node_index, box_ids, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
            tb.Barcode, tb.Status, tb.RoutePlan, tb.PlannedDurationMin, tb.ScheduledStart, tb.ActualStart, tb.ActualEnd, tb.CurrentNodeIndex, string(boxIDsJSON), tb.CreatedAt, tb.UpdatedAt)
        if err != nil {
            return err
        }
        transportID, err = res.LastInsertId()
        if err != nil {
            return err
        }
        auditLog := &entity.AuditLog{
            Actor:      "system",
            Action:     "create_transport",
            EntityType: "transport_box",
            EntityID:   &transportID,
            Details:    fmt.Sprintf("created transport box %s", barcode),
            CreatedAt:  time.Now(),
        }
        _, err = tx.ExecContext(ctx, `INSERT INTO audit_logs (actor, action, entity_type, entity_id, details, created_at) VALUES (?,?,?,?,?,?)`,
            auditLog.Actor, auditLog.Action, auditLog.EntityType, auditLog.EntityID, auditLog.Details, auditLog.CreatedAt)
        if err != nil {
            return err
        }
        return nil
    })
    if err != nil {
        return nil, err
    }

    tb.ID = transportID
    return tb, nil
}

func (s *TransportService) TransitionStatus(ctx context.Context, id int64, newStatus entity.TransportStatus) error {
    tb, err := s.repos.TransportBox.GetByID(ctx, id)
    if err != nil {
        return err
    }
    if tb == nil {
        return errors.New("transport box not found")
    }
    if err := status.ValidateTransition(string(tb.Status), string(newStatus)); err != nil {
        return err
    }

    now := time.Now()
    switch newStatus {
    case entity.TransportOutbound:
        // Transport only really begins at outbound: stamp the actual start
        // time and mark the contained sample tubes as in-transit here, not at
        // READY. Setting these earlier (at READY) recorded a start time and an
        // in-transit state before the box ever left the facility.
        if err := s.setActualStart(ctx, tb.ID, now); err != nil {
            return err
        }
        if err := s.markTubesInTransit(ctx, tb.BoxIDs); err != nil {
            return err
        }
    }
    return s.repos.TransportBox.UpdateStatus(ctx, id, newStatus)
}

func (s *TransportService) setActualStart(ctx context.Context, id int64, at time.Time) error {
    _, err := s.db.ExecContext(ctx, `UPDATE transport_boxes SET actual_start=?, updated_at=? WHERE id=?`, at, at, id)
    return err
}

func (s *TransportService) markTubesInTransit(ctx context.Context, boxIDs []int64) error {
    for _, boxID := range boxIDs {
        tubes, err := s.repos.Tube.ListByBox(ctx, boxID)
        if err != nil {
            return err
        }
        for _, tube := range tubes {
            if err := s.repos.Tube.UpdateStatus(ctx, tube.ID, entity.TubeInTransit); err != nil {
                return err
            }
        }
    }
    return nil
}

func (s *TransportService) GetTransportBox(ctx context.Context, id int64) (*entity.TransportBox, error) {
    return s.repos.TransportBox.GetByID(ctx, id)
}

func (s *TransportService) ListTransportBoxes(ctx context.Context, page, pageSize int) ([]entity.TransportBox, int, error) {
    return s.repos.TransportBox.List(ctx, page, pageSize)
}

func (s *TransportService) BindTemperatureLogger(ctx context.Context, transportID, loggerID int64) error {
    return s.repos.TransportBox.BindLogger(ctx, transportID, loggerID)
}
