package domain

// Status 是业务状态的字符串类型，约束取值范围。
type Status string

const (
	StatusDraft         Status = "DRAFT"
	StatusStored        Status = "STORED"
	StatusLocated       Status = "LOCATED"
	StatusPlanned       Status = "PLANNED"
	StatusBound         Status = "BOUND"
	StatusOutbound      Status = "OUTBOUND"
	StatusInTransit     Status = "IN_TRANSIT"
	StatusReturnPending Status = "RETURN_PENDING"
	StatusReturned      Status = "RETURNED"
	StatusCompleted     Status = "COMPLETED"
	StatusCancelled     Status = "CANCELLED"
	StatusFailed        Status = "FAILED"
	StatusPendingReview Status = "PENDING_REVIEW"
	StatusConfirmed     Status = "CONFIRMED"
	StatusOverdue       Status = "OVERDUE"
)

// IsTerminal 判断状态是否为终态。
func (s Status) IsTerminal() bool {
	switch s {
	case StatusCompleted, StatusCancelled, StatusFailed:
		return true
	default:
		return false
	}
}

// CanTransitionTo 检查状态迁移是否合法。
func (s Status) CanTransitionTo(target Status, allowed map[Status][]Status) bool {
	if s == target {
		return false
	}
	for _, t := range allowed[s] {
		if t == target {
			return true
		}
	}
	return false
}

// BoxStatusTransitions 定义冻存盒状态迁移表。
var BoxStatusTransitions = map[Status][]Status{
	StatusDraft:         {StatusStored, StatusLocated, StatusCancelled},
	StatusStored:        {StatusLocated, StatusCancelled},
	StatusLocated:       {StatusPlanned, StatusCancelled},
	StatusPlanned:       {StatusInTransit, StatusCancelled},
	StatusInTransit:     {StatusReturnPending, StatusFailed},
	StatusReturnPending: {StatusReturned, StatusFailed},
	StatusReturned:      {StatusCompleted},
}

// TubeStatusTransitions 定义样本管状态迁移表。
var TubeStatusTransitions = map[Status][]Status{
	StatusDraft:         {StatusStored, StatusLocated, StatusCancelled},
	StatusStored:        {StatusLocated, StatusCancelled},
	StatusLocated:       {StatusPlanned, StatusCancelled},
	StatusPlanned:       {StatusInTransit, StatusCancelled},
	StatusInTransit:     {StatusReturnPending, StatusFailed},
	StatusReturnPending: {StatusReturned, StatusFailed},
	StatusReturned:      {StatusCompleted},
}

// ContainerStatusTransitions 定义转运箱状态迁移表。
var ContainerStatusTransitions = map[Status][]Status{
	StatusDraft:         {StatusPlanned, StatusBound, StatusCancelled},
	StatusPlanned:       {StatusBound, StatusCancelled},
	StatusBound:         {StatusOutbound, StatusCancelled},
	StatusOutbound:      {StatusInTransit, StatusCancelled, StatusFailed},
	StatusInTransit:     {StatusReturnPending, StatusFailed},
	StatusReturnPending: {StatusReturned, StatusFailed},
	StatusReturned:      {StatusCompleted},
}

// LoggerStatusTransitions 定义温度记录仪状态迁移表。
var LoggerStatusTransitions = map[Status][]Status{
	StatusDraft:         {StatusBound, StatusCancelled},
	StatusBound:         {StatusInTransit, StatusCancelled},
	StatusInTransit:     {StatusReturnPending, StatusFailed},
	StatusReturnPending: {StatusReturned, StatusFailed},
	StatusReturned:      {StatusCompleted},
}

// HandoverStatusTransitions 定义交接单状态迁移表。
var HandoverStatusTransitions = map[Status][]Status{
	StatusDraft:         {StatusPendingReview, StatusCancelled},
	StatusPendingReview: {StatusConfirmed, StatusCancelled},
	StatusConfirmed:     {StatusCompleted, StatusCancelled},
}
