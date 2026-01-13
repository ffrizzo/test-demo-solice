package pdf

import (
	"bytes"
	"fmt"
	"time"

	"go-service/internal/models"

	"github.com/jung-kurt/gofpdf"
)

// GenerateStudentReport creates a PDF report for the given student
func GenerateStudentReport(student *models.Student) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Set font
	pdf.SetFont("Arial", "B", 20)
	pdf.SetTextColor(0, 0, 128)

	// Title
	pdf.CellFormat(0, 15, "Student Report", "", 0, "C", false, 0, "")
	pdf.Ln(20)

	// Report generation date
	pdf.SetFont("Arial", "", 10)
	pdf.SetTextColor(0, 0, 0)
	pdf.CellFormat(0, 8, fmt.Sprintf("Generated on: %s", time.Now().Format("January 2, 2006 at 3:04 PM")), "", 0, "R", false, 0, "")
	pdf.Ln(10)

	// Student Information Section
	pdf.SetFont("Arial", "B", 16)
	pdf.SetTextColor(0, 0, 128)
	pdf.CellFormat(0, 10, "Student Information", "", 0, "L", false, 0, "")
	pdf.Ln(8)

	pdf.SetFont("Arial", "", 11)
	pdf.SetTextColor(0, 0, 0)
	pdf.SetFillColor(245, 245, 245)

	// Basic Information
	writeField(pdf, "Student ID", fmt.Sprintf("%d", student.ID))
	writeField(pdf, "Name", student.Name)
	writeField(pdf, "Email", student.Email)
	writeField(pdf, "Phone", student.Phone)
	writeField(pdf, "Gender", student.Gender)
	writeField(pdf, "Date of Birth", student.DOB)
	writeField(pdf, "System Access", getSystemAccessStatus(student.SystemAccess))

	pdf.Ln(5)

	// Academic Information
	pdf.SetFont("Arial", "B", 16)
	pdf.SetTextColor(0, 0, 128)
	pdf.CellFormat(0, 10, "Academic Information", "", 0, "L", false, 0, "")
	pdf.Ln(8)

	pdf.SetFont("Arial", "", 11)
	pdf.SetTextColor(0, 0, 0)

	writeField(pdf, "Class", student.Class)
	writeField(pdf, "Section", student.Section)
	writeField(pdf, "Roll Number", fmt.Sprintf("%d", student.Roll))
	writeField(pdf, "Admission Date", student.AdmissionDate)
	if student.ReporterName != "" {
		writeField(pdf, "Class Teacher", student.ReporterName)
	}

	pdf.Ln(5)

	// Parent/Guardian Information
	pdf.SetFont("Arial", "B", 16)
	pdf.SetTextColor(0, 0, 128)
	pdf.CellFormat(0, 10, "Parent/Guardian Information", "", 0, "L", false, 0, "")
	pdf.Ln(8)

	pdf.SetFont("Arial", "", 11)
	pdf.SetTextColor(0, 0, 0)

	if student.FatherName != "" {
		writeField(pdf, "Father's Name", student.FatherName)
		if student.FatherPhone != "" {
			writeField(pdf, "Father's Phone", student.FatherPhone)
		}
	}

	if student.MotherName != "" {
		writeField(pdf, "Mother's Name", student.MotherName)
		if student.MotherPhone != "" {
			writeField(pdf, "Mother's Phone", student.MotherPhone)
		}
	}

	if student.GuardianName != "" {
		writeField(pdf, "Guardian's Name", student.GuardianName)
		writeField(pdf, "Guardian's Phone", student.GuardianPhone)
		writeField(pdf, "Relation", student.RelationOfGuardian)
	}

	pdf.Ln(5)

	// Address Information
	pdf.SetFont("Arial", "B", 16)
	pdf.SetTextColor(0, 0, 128)
	pdf.CellFormat(0, 10, "Address Information", "", 0, "L", false, 0, "")
	pdf.Ln(8)

	pdf.SetFont("Arial", "", 11)
	pdf.SetTextColor(0, 0, 0)

	writeField(pdf, "Current Address", student.CurrentAddress)
	writeField(pdf, "Permanent Address", student.PermanentAddress)

	// Footer
	pdf.SetY(-15)
	pdf.SetFont("Arial", "I", 8)
	pdf.SetTextColor(128, 128, 128)
	pdf.CellFormat(0, 10, fmt.Sprintf("Page %d", pdf.PageNo()), "", 0, "C", false, 0, "")

	// Generate PDF bytes
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// writeField is a helper function to write a field label and value
func writeField(pdf *gofpdf.Fpdf, label, value string) {
	pdf.SetFont("Arial", "B", 10)
	width := 50.0
	pdf.CellFormat(width, 7, label+":", "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(0, 7, value, "", 0, "L", false, 0, "")
	pdf.Ln(7)
}

// getSystemAccessStatus converts boolean to readable string
func getSystemAccessStatus(access bool) string {
	if access {
		return "Enabled"
	}
	return "Disabled"
}
