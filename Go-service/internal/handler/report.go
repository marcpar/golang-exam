package handler

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/school-mgmt/go-service/internal/pdf"
)

// toPDFStudent converts the API response model to the pdf package's model.
func toPDFStudent(s *Student) pdf.Student {
	deref := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	return pdf.Student{
		ID:                 s.ID,
		Name:               s.Name,
		Email:              s.Email,
		SystemAccess:       s.SystemAccess,
		Phone:              deref(s.Phone),
		Gender:             deref(s.Gender),
		DOB:                deref(s.DOB),
		Class:              deref(s.Class),
		Section:            deref(s.Section),
		Roll:               deref(s.Roll),
		FatherName:         deref(s.FatherName),
		FatherPhone:        deref(s.FatherPhone),
		MotherName:         deref(s.MotherName),
		MotherPhone:        deref(s.MotherPhone),
		GuardianName:       deref(s.GuardianName),
		GuardianPhone:      deref(s.GuardianPhone),
		RelationOfGuardian: deref(s.RelationOfGuardian),
		CurrentAddress:     deref(s.CurrentAddress),
		PermanentAddress:   deref(s.PermanentAddress),
		AdmissionDate:      deref(s.AdmissionDate),
		ReporterName:       deref(s.ReporterName),
	}
}

// HandleStudentReport is the GET /api/v1/students/{id}/report handler.
// It fetches student data from the Node.js backend and streams a PDF response.
func (c *NodeClient) HandleStudentReport(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	student, err := c.fetchStudent(id)
	if err != nil {
		log.Printf("ERROR fetching student %s: %v", id, err)
		http.Error(w, "Failed to fetch student data from Node.js API", http.StatusBadGateway)
		return
	}
	if student == nil {
		http.Error(w, fmt.Sprintf("Student with id %s not found", id), http.StatusNotFound)
		return
	}

	pdfBytes, err := pdf.GenerateReport(toPDFStudent(student))
	if err != nil {
		log.Printf("ERROR generating PDF for student %s: %v", id, err)
		http.Error(w, "Failed to generate PDF report", http.StatusInternalServerError)
		return
	}

	filename := fmt.Sprintf("student_%s_report.pdf", id)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(pdfBytes)))
	w.WriteHeader(http.StatusOK)
	w.Write(pdfBytes)
}
