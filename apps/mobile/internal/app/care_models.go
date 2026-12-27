package app

// CareInviteCreated adalah undangan yang baru dibuat. Kode dan QR hanya
// ditampilkan sekali.
type CareInviteCreated struct {
	ID          string `json:"id"`
	PatientID   string `json:"patientId"`
	Code        string `json:"code"`
	QRPayload   string `json:"qrPayload"`
	Role        string `json:"role"`
	Relation    string `json:"relation"`
	InviteEmail string `json:"inviteEmail"`
	ExpiresAt   string `json:"expiresAt"`
}

// CareInvitePreview adalah pratinjau undangan sebelum diterima.
type CareInvitePreview struct {
	InviteID      string `json:"inviteId"`
	PatientID     string `json:"patientId"`
	PatientName   string `json:"patientName"`
	OwnerName     string `json:"ownerName"`
	OwnerRelation string `json:"ownerRelation"`
	Relation      string `json:"relation"`
	Role          string `json:"role"`
	ExpiresAt     string `json:"expiresAt"`
}

// CareLinkView adalah tautan caregiver atau undangan pending.
type CareLinkView struct {
	ID            string `json:"id"`
	PatientID     string `json:"patientId"`
	PatientName   string `json:"patientName"`
	CaregiverName string `json:"caregiverName"`
	CaregiverID   string `json:"caregiverId"`
	InviteEmail   string `json:"inviteEmail"`
	Relation      string `json:"relation"`
	Role          string `json:"role"`
	Status        string `json:"status"`
	InvitedBy     string `json:"invitedBy"`
	ExpiresAt     string `json:"expiresAt"`
	DecidedAt     string `json:"decidedAt"`
	CreatedAt     string `json:"createdAt"`
	Direction     string `json:"direction"`
}

// CarePatientView adalah pasien yang dapat diakses akun, baik milik sendiri
// maupun lewat tautan caregiver.
type CarePatientView struct {
	ID           string `json:"id"`
	DisplayName  string `json:"displayName"`
	Relation     string `json:"relation"`
	Role         string `json:"role"`
	Timezone     string `json:"timezone"`
	IsOwner      bool   `json:"isOwner"`
	Adherence7d  *int   `json:"adherence7d"`
	Adherence30d *int   `json:"adherence30d"`
}

// CareOverviewView merangkum kepatuhan pasien untuk rentang 7 atau 30 hari.
type CareOverviewView struct {
	PatientID    string `json:"patientId"`
	DisplayName  string `json:"displayName"`
	Range        string `json:"range"`
	Role         string `json:"role"`
	IsOwner      bool   `json:"isOwner"`
	AdherencePct *int   `json:"adherencePct"`
	Scheduled    int    `json:"scheduled"`
	TakenOnTime  int    `json:"takenOnTime"`
	TakenLate    int    `json:"takenLate"`
	Skipped      int    `json:"skipped"`
	Missed       int    `json:"missed"`
	PRNTaken     int    `json:"prnTaken"`
}

// CareDoseSlotView adalah satu jadwal dosis pada hari berjalan.
type CareDoseSlotView struct {
	Key            string `json:"key"`
	MedicationID   string `json:"medicationId"`
	MedicationName string `json:"medicationName"`
	DoseText       string `json:"doseText"`
	TimeID         string `json:"timeId"`
	Time           string `json:"time"`
	Label          string `json:"label"`
	Hour           int    `json:"hour"`
	Minute         int    `json:"minute"`
	Status         string `json:"status"`
}

// CareTodayView adalah dosis terjadwal pasien pada hari berjalan.
type CareTodayView struct {
	PatientID string             `json:"patientId"`
	Date      string             `json:"date"`
	Items     []CareDoseSlotView `json:"items"`
	Taken     int                `json:"taken"`
	Total     int                `json:"total"`
}

// CareMedicationView adalah obat pasien yang ditampilkan ke caregiver.
type CareMedicationView struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	DoseText     string   `json:"doseText"`
	DoseValue    string   `json:"doseValue"`
	DoseUnit     string   `json:"doseUnit"`
	StrengthNote string   `json:"strengthNote"`
	MealRelation string   `json:"mealRelation"`
	AsNeeded     bool     `json:"asNeeded"`
	Active       bool     `json:"active"`
	Times        []string `json:"times"`
}

// CareStockView adalah sisa stok satu obat.
type CareStockView struct {
	MedicationID string `json:"medicationId"`
	Name         string `json:"name"`
	CurrentQty   string `json:"currentQty"`
	Unit         string `json:"unit"`
	ThresholdQty string `json:"thresholdQty"`
	RefillNeeded bool   `json:"refillNeeded"`
}

// CareNoteView adalah catatan pasien yang dibagikan ke caregiver.
type CareNoteView struct {
	ID         string `json:"id"`
	Date       string `json:"date"`
	Kind       string `json:"kind"`
	Text       string `json:"text"`
	Author     string `json:"author"`
	AuthorKind string `json:"authorKind"`
}

// CarePatientDetail adalah kumpulan data yang dibutuhkan halaman pendamping.
type CarePatientDetail struct {
	Overview    CareOverviewView     `json:"overview"`
	Today       CareTodayView        `json:"today"`
	Medications []CareMedicationView `json:"medications"`
	Stock       []CareStockView      `json:"stock"`
	Notes       []CareNoteView       `json:"notes"`
}
