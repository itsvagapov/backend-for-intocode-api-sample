package transport

import (
	"github.com/gin-gonic/gin"
	"github.com/intocode/intocode-backend-api-sample/internal/services"
)

func RegisterRoutes(
	router *gin.Engine,
	groupService services.GroupService,
	studentService services.StudentService,
	noteService services.NoteService,
	paymentService services.PaymentService,
) {
	groupHandler := NewGroupHandler(groupService)
	studentHandler := NewStudentHandler(studentService)
	noteHandler := NewNoteHandler(noteService)
	paymentHandler := NewPaymentHandler(paymentService)

	groupHandler.RegisterRoutes(router)
	studentHandler.RegisterRoutes(router)
	noteHandler.RegisterRoutes(router)
	paymentHandler.RegisterRoutes(router)
}