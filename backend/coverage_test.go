package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// businessRuleTests maps every BR-* rule in docs/business-rules.md to the
// automated tests that cover it (BR-GEN-05). Test names are resolved across the
// whole backend module, so unit, integration and resolver tests all count.
var businessRuleTests = map[string][]string{
	// General and data integrity.
	"BR-GEN-01": {"TestValidRoleNamesAreExactlyTheFourProductRoles"},
	"BR-GEN-02": {"TestSetUserRoleReplacesRoleAndProtectsLastAdmin"},
	"BR-GEN-03": {"TestMoneyRoundTrip", "TestParseMoney"},
	"BR-GEN-04": {"TestPlaceOrderComputesTaxAndSnapshotsRate"},
	"BR-GEN-05": {"TestEveryBusinessRuleHasATest"},
	"BR-GEN-06": {"TestReceivePurchaseOrderRejectsDuplicateLineReceipt"},
	"BR-GEN-07": {"TestLocalDateUsesShopTimezone"},
	"BR-GEN-08": {"TestPlaceOrderComputesTaxAndSnapshotsRate"},
	"BR-GEN-09": {"TestFinancialRecordsAreNotHardDeleted"},
	"BR-GEN-10": {"TestEncodeIDIsDeterministicAndOpaque", "TestEncodeDecodeIDRoundTrip"},

	// Identity, roles and access.
	"BR-ACC-01": {"TestCreateCategoryRejectsUnauthenticated"},
	"BR-ACC-02": {"TestCreateCategoryRejectsNonAdmin"},
	"BR-ACC-03": {"TestRecordPaymentCustomerPaysOwnOnly"},
	"BR-ACC-04": {"TestAnonymousAccessIsLimitedToTheCatalog"},
	"BR-ACC-05": {"TestHashPasswordUsesArgon2id"},
	"BR-ACC-06": {"TestRefreshRotatesToken", "TestRefreshRejectsReplayedToken"},
	"BR-ACC-07": {"TestLoginRejectsInactiveUser", "TestSetUserActiveProtectsLastAdminAndRevokesTokens"},
	"BR-ACC-08": {"TestStaffAccountsRequireAnAdminWhileRegistrationCreatesCustomers"},
	"BR-ACC-09": {"TestSetUserRoleReplacesRoleAndProtectsLastAdmin"},
	"BR-ACC-10": {"TestOwnProfileOnlyWithoutAdminRights"},

	// Catalog.
	"BR-CAT-01": {"TestProductAndModifierPricesAreValidated"},
	"BR-CAT-02": {"TestUnsellableProductsCannotBeOrdered"},
	"BR-CAT-03": {"TestArchiveAndRestoreProduct"},
	"BR-CAT-04": {"TestArchiveAndRestoreCategory"},
	"BR-CAT-05": {"TestCreateModifierGroupBounds", "TestUpdateModifierGroupBounds"},
	"BR-CAT-06": {"TestModifierSelectionsMustMatchAttachedGroups"},
	"BR-CAT-07": {"TestMediaUploadValidatesContent"},
	"BR-CAT-08": {"TestCatalogPriceChangesDoNotRewriteOrders"},

	// Pricing, tax and promotions.
	"BR-PRICE-01": {"TestLineTotalMultipliesUnitPriceAndQuantity"},
	"BR-PRICE-02": {"TestTaxRoundsHalfUp"},
	"BR-PRICE-03": {"TestPricePromotionFixedIsCappedAtSubtotal", "TestPricePromotionMaxDiscountCaps"},
	"BR-PRICE-04": {"TestManualDiscountIsAdminOnly"},
	"BR-PRICE-05": {"TestPlaceOrderComputesTaxAndSnapshotsRate"},
	"BR-PROMO-01": {"TestPricePromotionRejections"},
	"BR-PROMO-02": {"TestPricePromotionUsageLimits"},
	"BR-PROMO-03": {"TestAnOrderAcceptsAtMostOnePromotion"},
	"BR-PROMO-04": {"TestValidatePromotionValues"},
	"BR-PROMO-05": {"TestPricePromotionRejections"},
	"BR-PROMO-06": {"TestOnlyAdminsManagePromotions"},

	// Order lifecycle.
	"BR-ORD-01": {"TestAdvanceStatusFollowsBRORD02TransitionTable"},
	"BR-ORD-02": {"TestAdvanceStatusFollowsBRORD02TransitionTable"},
	"BR-ORD-03": {"TestAdvanceStatusFollowsBRORD02TransitionTable"},
	"BR-ORD-04": {"TestCompleteOrderRequiresZeroBalance", "TestForcedCompletionRequiresAdminAndReason"},
	"BR-ORD-05": {"TestCancelledOrderRequiresZeroNetPaid"},
	"BR-ORD-06": {"TestOrderNumbersAreServerAssignedAndUnique"},
	"BR-ORD-07": {"TestOrderItemsSnapshotCatalogValues"},
	"BR-ORD-08": {"TestOrdersRejectEmptyOrZeroQuantityItems"},
	"BR-ORD-09": {"TestAdvanceStatusRecordsHistory"},
	"BR-ORD-10": {"TestAdvanceStatusRejectsStaleState"},

	// Payments and refunds.
	"BR-PAY-01": {"TestRecordPaymentRejectsInvalidInput"},
	"BR-PAY-02": {"TestRecordPaymentBalanceAndState"},
	"BR-PAY-03": {"TestRecordPaymentBalanceAndState"},
	"BR-PAY-04": {"TestRecordPaymentRequiresUniqueQRReference"},
	"BR-PAY-05": {"TestIssueRefundRules"},
	"BR-PAY-06": {"TestIssueRefundRules"},
	"BR-PAY-07": {"TestRecordPaymentCustomerPaysOwnOnly"},
	"BR-PAY-08": {"TestPaymentsAndRefundsAreImmutable"},
	"BR-PAY-09": {"TestRecordPaymentBalanceAndState", "TestIssueRefundRules"},
	"BR-PAY-10": {"TestReceiptAssemblesShopIdentityAndCashier", "TestGraphPaymentWithReceiptFields"},

	// Preparation.
	"BR-PREP-01": {"TestPreparationQueueIsFIFOAndHidesContactData"},
	"BR-PREP-02": {"TestPreparationQueueIsFIFOAndHidesContactData"},
	"BR-PREP-03": {"TestAdvanceStatusFollowsBRORD02TransitionTable"},
	"BR-PREP-04": {"TestAdvanceStatusFollowsBRORD02TransitionTable"},
	"BR-PREP-05": {"TestCustomersCanOnlyTrackTheirOwnOrders"},
	"BR-PREP-06": {"TestRecipeVisibility"},

	// Recipes and inventory.
	"BR-RCP-01": {"TestRecipeLinesRequireAPositiveQuantity"},
	"BR-RCP-02": {"TestConsumeRecipeStock"},
	"BR-RCP-03": {"TestProductWithoutRecipeConsumesNoStock"},
	"BR-INV-01": {"TestAddStockNeverGoesNegative"},
	"BR-INV-02": {"TestIngredientCRUDAndAdjustment"},
	"BR-INV-03": {"TestConsumeRecipeStock"},
	"BR-INV-04": {"TestAdjustStockRequiresAdminAndReason"},
	"BR-INV-05": {"TestReceivePurchaseOrderPartial"},
	"BR-INV-06": {"TestLowStockList"},
	"BR-INV-07": {"TestIngredientCRUDAndAdjustment"},

	// Suppliers and purchasing.
	"BR-PUR-01": {"TestCreatePurchaseOrderRejectsInactiveSupplier"},
	"BR-PUR-02": {"TestPurchaseOrderLifecycle"},
	"BR-PUR-03": {"TestPurchaseOrderLifecycle"},
	"BR-PUR-04": {"TestReceivePurchaseOrderPartial"},
	"BR-PUR-05": {"TestOnlyAdminsManagePurchasing"},

	// Expenses.
	"BR-EXP-01": {"TestExpenseFieldsAreValidated"},
	"BR-EXP-02": {"TestExpensesAreAdminOnlyAndAudited"},
	"BR-EXP-03": {"TestExpenseTotalsUseShopLocalDates"},

	// Employees and users.
	"BR-EMP-01": {"TestCustomersCannotBeEmployees"},
	"BR-EMP-02": {"TestEmailUniquenessIsCaseInsensitive"},
	"BR-EMP-03": {"TestSetUserActiveProtectsLastAdminAndRevokesTokens"},
	"BR-EMP-04": {"TestEmployeesWithHistoryAreDeactivatedNotDeleted"},
	"BR-EMP-05": {"TestRoleChangesApplyToLaterRequests"},
	"BR-EMP-06": {"TestSetUserRoleReplacesRoleAndProtectsLastAdmin"},

	// Customers and privacy.
	"BR-CUST-01": {"TestStaffAccountsRequireAnAdminWhileRegistrationCreatesCustomers"},
	"BR-CUST-02": {"TestCustomersSeeOnlyTheirOwnData", "TestCustomersCanOnlyTrackTheirOwnOrders"},
	"BR-CUST-03": {"TestAnonymizedCustomerKeepsFinancialHistory"},
	"BR-CUST-04": {"TestPreparationQueueIsFIFOAndHidesContactData"},

	// Reports.
	"BR-RPT-01": {"TestLocalDateUsesShopTimezone", "TestTimezoneBucketingRespected"},
	"BR-RPT-02": {"TestPeriodTotalsExcludesCancelledOrders"},
	"BR-RPT-03": {"TestNetSalesSubtractsRefunds", "TestProfitIsNetSalesMinusExpensesAndPurchases"},
	"BR-RPT-04": {"TestTopItemsPopulated"},
	"BR-RPT-05": {"TestPaymentMethodSplitSumsToGross"},
	"BR-RPT-06": {"TestCashiersAreLimitedToTodaysReports"},
	"BR-RPT-07": {"TestInventoryReportReadsStockMovements"},

	// Audit and settings.
	"BR-AUD-01": {"TestPrivilegedMutationsAreAudited"},
	"BR-AUD-02": {"TestAuditLogsAreAdminOnly"},
	"BR-SET-01": {"TestSettingsUpdateRejectsInvalidValues"},
	"BR-SET-02": {"TestSettingsUpdateValidatesConfiguration", "TestPlaceOrderComputesTaxAndSnapshotsRate"},
	"BR-SET-03": {"TestDisablingAPaymentMethodKeepsRecordedPayments"},

	// Media.
	"BR-MEDIA-01": {"TestMediaUploadRequiresProductManage", "TestMediaHandlerNestedKey"},
	"BR-MEDIA-02": {"TestMediaUploadValidatesContent", "TestMediaUploadDerivesTypeFromContentAndGeneratesKey"},
	"BR-MEDIA-03": {"TestMediaUploadDerivesTypeFromContentAndGeneratesKey"},
	"BR-MEDIA-04": {"TestImageReplacementDeletesTheOldObjectAfterTheUpdate", "TestFailedImageUpdateKeepsTheOldObject"},
}

var ruleIDPattern = regexp.MustCompile(`BR-[A-Z]+-\d+`)

// TestBusinessRulesHaveTests enforces BR-GEN-05: every rule in
// docs/business-rules.md maps to at least one existing automated test.
func TestEveryBusinessRuleHasATest(t *testing.T) {
	doc, err := os.ReadFile("../docs/business-rules.md")
	if err != nil {
		t.Skipf("business rules document unavailable: %v", err)
	}
	documented := map[string]bool{}
	for _, id := range ruleIDPattern.FindAllString(string(doc), -1) {
		documented[id] = true
	}
	if len(documented) == 0 {
		t.Fatal("no business rules parsed from the document")
	}
	testNames := scanTestNames(t)

	for id := range documented {
		names, ok := businessRuleTests[id]
		if !ok || len(names) == 0 {
			t.Errorf("rule %s has no mapped automated test", id)
			continue
		}
		for _, name := range names {
			if !testNames[name] {
				t.Errorf("rule %s maps to missing test %q", id, name)
			}
		}
	}
	for id := range businessRuleTests {
		if !documented[id] {
			t.Errorf("mapping for unknown rule %s", id)
		}
	}
}

// scanTestNames collects every Test* function declared in the backend module.
func scanTestNames(t *testing.T) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	pattern := regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]*)\(`)
	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == "node_modules" || strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, match := range pattern.FindAllStringSubmatch(string(data), -1) {
			names[match[1]] = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan tests: %v", err)
	}
	return names
}
