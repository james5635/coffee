package resolver

import "github.com/james5635/coffee/backend/service"

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	Menu             service.MenuService
	Ordering         service.OrderService
	Payments         service.PaymentService
	Auth             service.AuthService
	Reports          service.ReportsService
	Inventory        service.InventoryService
	PromotionService service.PromotionService
	ExpenseService   service.ExpenseService
	EmployeeService  service.EmployeeService
	CustomerService  service.CustomerService
	Settings         service.SettingsService
	Media            service.MediaService
	LoginScreen      service.LoginScreenService
	Audit            service.AuditService
	ChatService      service.ChatService
}
