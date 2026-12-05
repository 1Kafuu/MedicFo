package model

// QueueStats adalah ringkasan outbox dan queue yang dikirim ke admin.
// QueueError diisi bila Redis tidak dapat dibaca; statistik PostgreSQL tetap
// dikirim karena data itu masih dibutuhkan saat Redis bermasalah.
type QueueStats struct {
	OutboxPending     int        `json:"outboxPending"`
	OutboxPublished   int        `json:"outboxPublished"`
	OldestPendingAge  string     `json:"oldestPendingAge"`
	NotificationsSent int        `json:"notificationsSent"`
	Queue             *QueueInfo `json:"queue,omitempty"`
	QueueError        string     `json:"queueError,omitempty"`
}

// QueueInfo adalah salinan sebagian asynq.QueueInfo agar model tidak
// bergantung pada library eksternal dan bentuk respons API tetap stabil.
type QueueInfo struct {
	Name      string `json:"name"`
	Pending   int    `json:"pending"`
	Active    int    `json:"active"`
	Scheduled int    `json:"scheduled"`
	Retry     int    `json:"retry"`
	Archived  int    `json:"archived"`
	Completed int    `json:"completed"`
	Processed int    `json:"processedToday"`
	Failed    int    `json:"failedToday"`
}
