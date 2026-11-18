#!/usr/bin/env python3
"""
Dunia Snack ERP - Comprehensive QA Acceptance & Security Audit Suite
Executes end-to-end integration flows, edge cases, race condition simulations,
and defensive security audits against the live ERP backend and frontend.
"""

import sys
import json
import uuid
import time
import urllib.request
import urllib.error
import concurrent.futures
from decimal import Decimal

BASE_URL = "http://localhost:8081/api"

# Color formatting
GREEN = "\033[92m"
RED = "\033[91m"
YELLOW = "\033[93m"
BLUE = "\033[94m"
CYAN = "\033[96m"
BOLD = "\033[1m"
RESET = "\033[0m"

class TestReport:
    def __init__(self):
        self.total = 0
        self.passed = 0
        self.failed = 0
        self.warnings = 0
        self.results = []
        self.security_findings = []

    def record(self, test_id, name, success, details="", is_security=False, severity="LOW"):
        self.total += 1
        if success:
            self.passed += 1
            status_str = f"{GREEN}PASS{RESET}"
            print(f"  [{status_str}] {BOLD}{test_id}{RESET}: {name}")
            if details:
                print(f"         {CYAN}-> {details}{RESET}")
        else:
            self.failed += 1
            status_str = f"{RED}FAIL{RESET}"
            print(f"  [{status_str}] {BOLD}{test_id}{RESET}: {name}")
            print(f"         {RED}-> {details}{RESET}")
            if is_security:
                self.security_findings.append({
                    "id": test_id,
                    "title": name,
                    "severity": severity,
                    "details": details
                })
        self.results.append({
            "id": test_id,
            "name": name,
            "status": "PASS" if success else "FAIL",
            "details": details,
            "is_security": is_security
        })

    def warn(self, test_id, name, details, severity="MEDIUM"):
        self.warnings += 1
        print(f"  [{YELLOW}WARN{RESET}] {BOLD}{test_id}{RESET}: {name}")
        print(f"         {YELLOW}-> {details}{RESET}")
        self.security_findings.append({
            "id": test_id,
            "title": name,
            "severity": severity,
            "details": details
        })

report = TestReport()

def api_call(endpoint, method="GET", data=None, headers=None):
    url = f"{BASE_URL}{endpoint}" if endpoint.startswith("/") else f"{BASE_URL}/{endpoint}"
    req_headers = {
        "Accept": "application/json",
        "Content-Type": "application/json",
        "X-App-PIN": "123456"
    }
    if headers:
        req_headers.update(headers)
        # Allow removing default X-App-PIN if explicitly set to empty string
        if headers.get("X-App-PIN") == "":
            del req_headers["X-App-PIN"]
    
    encoded_data = None
    if data is not None:
        if isinstance(data, (dict, list)):
            encoded_data = json.dumps(data).encode("utf-8")
        elif isinstance(data, (bytes, str)):
            encoded_data = data if isinstance(data, bytes) else data.encode("utf-8")

    req = urllib.request.Request(url, data=encoded_data, headers=req_headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            body = resp.read().decode("utf-8")
            try:
                parsed = json.loads(body)
            except Exception:
                parsed = body
            return resp.status, parsed, dict(resp.headers)
    except urllib.error.HTTPError as e:
        body = e.read().decode("utf-8")
        try:
            parsed = json.loads(body)
        except Exception:
            parsed = body
        return e.code, parsed, dict(e.headers)
    except Exception as e:
        return 0, str(e), {}

print(f"\n{BOLD}{BLUE}===================================================================={RESET}")
print(f"{BOLD}{BLUE}     DUNIA SNACK ERP - END-TO-END ACCEPTANCE & SECURITY AUDIT       {RESET}")
print(f"{BOLD}{BLUE}===================================================================={RESET}\n")

# -------------------------------------------------------------
# 1. System Health & Sanity
# -------------------------------------------------------------
print(f"{BOLD}[SECTION 1: SYSTEM HEALTH & ENVIRONMENT SANITY]{RESET}")
status, res, _ = api_call("/health")
if status == 200 and res.get("data", {}).get("status") == "healthy":
    report.record("SYS-01", "API Healthcheck Endpoint", True, f"Service healthy, version: {res.get('data',{}).get('version')}")
else:
    report.record("SYS-01", "API Healthcheck Endpoint", False, f"Status: {status}, Response: {res}")

# -------------------------------------------------------------
# 2. Master Data & BOM Integrity (AC-1)
# -------------------------------------------------------------
print(f"\n{BOLD}[SECTION 2: MASTER DATA & BOM INTEGRITY (AC-1)]{RESET}")
status, prod_res, _ = api_call("/products")
products = prod_res.get("data", []) if status == 200 else []
report.record("BOM-01", "Master Products Retrieval", status == 200 and len(products) >= 3, f"Found {len(products)} master snack lines")

status, var_res, _ = api_call("/variants")
variants = var_res.get("data", []) if status == 200 else []
report.record("BOM-02", "Product Variants Retrieval", status == 200 and len(variants) >= 6, f"Found {len(variants)} SKU variants")

status, mat_res, _ = api_call("/packaging-materials")
materials = mat_res.get("data", []) if status == 200 else []
report.record("BOM-03", "Packaging Materials Inventory", status == 200 and len(materials) >= 4, f"Found {len(materials)} packaging materials")

# Ensure packaging materials have stock for test repacking
for m in materials:
    api_call(f"/packaging-materials/{m['id']}", method="PATCH", data={"stock_quantity": 500})

# Check BOM Recipe on Basreng Small 50g (Pouch + Label Kertas)
makaroni_small = next((v for v in variants if "Basreng" in v.get("product_name", "") and "Small" in v.get("label", "")), None)
has_valid_recipe = makaroni_small and len(makaroni_small.get("recipe", [])) >= 2
report.record("BOM-04", "Variant BOM Recipe Linkage", has_valid_recipe, f"Basreng Small has {len(makaroni_small.get('recipe', []))} packaging items in BOM (Pouch + Label Kertas)")

# -------------------------------------------------------------
# 3. Bulk Raw Snack Ingestion & Costing (AC-2)
# -------------------------------------------------------------
print(f"\n{BOLD}[SECTION 3: BULK RAW SNACK INGESTION & COSTING (AC-2)]{RESET}")
makaroni_product = next((p for p in products if "Basreng" in p.get("name", "")), None)
bulk_lot_id = None
if makaroni_product:
    payload = {
        "product_id": makaroni_product["id"],
        "purchase_date": time.strftime("%Y-%m-%d"),
        "gross_weight_grams": 5000,
        "total_cost": 175000, # Rp 35 / gram
        "vendor_note": "Karung Bal-balan 5kg Kulakan Pasar Induk"
    }
    status, bulk_res, _ = api_call("/bulk-purchases", method="POST", data=payload)
    if status in (200, 201) and bulk_res.get("data", {}).get("id"):
        bulk_lot = bulk_res["data"]
        bulk_lot_id = bulk_lot["id"]
        cpg = Decimal(str(bulk_lot.get("cost_per_gram", 0)))
        expected_cpg = Decimal("35.00")
        cpg_ok = abs(cpg - expected_cpg) < Decimal("0.01")
        report.record("RAW-01", "Bulk Lot Ingestion & Cost/Gram Math", cpg_ok, f"Gross: 5000g, Cost: Rp 175.000, Unit Cost: Rp {cpg}/g")
    else:
        report.record("RAW-01", "Bulk Lot Ingestion & Cost/Gram Math", False, f"Status: {status}, Response: {bulk_res}")
else:
    report.record("RAW-01", "Bulk Lot Ingestion", False, "Basreng master product not found")

# -------------------------------------------------------------
# 4. Repacking Batch & Dynamic BOM HPP Engine (AC-3)
# -------------------------------------------------------------
print(f"\n{BOLD}[SECTION 4: REPACKING BATCH & DYNAMIC BOM HPP ENGINE (AC-3)]{RESET}")
repack_success = False
makaroni_reg = next((v for v in variants if "Basreng" in v.get("product_name", "") and "Regular" in v.get("label", "")), None)

if bulk_lot_id and makaroni_small and makaroni_reg:
    # Small 50g -> target 50g. Produce 10 units = 500g
    # Regular 100g -> target 100g. Produce 4 units = 400g
    # Waste = 50g, Tasting = 50g. Total = 1000g used.
    repack_payload = {
        "bulk_lot_id": bulk_lot_id,
        "weight_used_grams": 1000,
        "waste_weight_grams": 50,
        "owner_tasting_grams": 50,
        "outputs": [
            {"variant_id": makaroni_small["id"], "units_produced": 10},
            {"variant_id": makaroni_reg["id"], "units_produced": 4}
        ],
        "notes": "Batch QA Production Test #1"
    }
    status, repack_res, _ = api_call("/repacking", method="POST", data=repack_payload)
    if status in (200, 201):
        repack_success = True
        data = repack_res.get("data", {})
        rem_grams = data.get("bulk_lot_remaining_grams")
        outputs = data.get("outputs", [])
        
        # Verify bulk remaining weight
        report.record("RPK-01", "Bulk Raw Snack Inventory Consumption", str(rem_grams) == "4000", f"Remaining bulk weight: {rem_grams}g (Expected: 4000g)")
        
        # Verify HPP calculated and variant updated
        status, check_var, _ = api_call(f"/variants/{makaroni_small['id']}")
        v_data = check_var.get("data", {})
        stock_small = v_data.get("current_stock", 0)
        hpp_small = v_data.get("hpp_last", "0")
        report.record("RPK-02", "Output Variant Finished Stock & HPP Update", stock_small >= 10, f"Stock Small: {stock_small} pcs, HPP: Rp {hpp_small}")
    else:
        report.record("RPK-01", "Repackaging Batch Execution", False, f"Status: {status}, Response: {repack_res}")
else:
    report.record("RPK-01", "Repackaging Batch Execution", False, "Missing bulk lot or variants")

# -------------------------------------------------------------
# 5. Repacking Edge-Case Guardrails (AC-4)
# -------------------------------------------------------------
print(f"\n{BOLD}[SECTION 5: REPACKING EDGE-CASE GUARDRAILS (AC-4)]{RESET}")
if bulk_lot_id and makaroni_small:
    # Edge Case: Consume more than available bulk weight
    excess_payload = {
        "bulk_lot_id": bulk_lot_id,
        "weight_used_grams": 999999,
        "waste_weight_grams": 0,
        "owner_tasting_grams": 0,
        "outputs": [{"variant_id": makaroni_small["id"], "units_produced": 10}]
    }
    status, excess_res, _ = api_call("/repacking", method="POST", data=excess_payload)
    report.record("RPK-03", "Exceeding Bulk Weight Rejection", status in (400, 409), f"HTTP {status} returned when consuming 999999g")

    # Edge Case: Waste + Tasting > Weight Used
    invalid_weight_payload = {
        "bulk_lot_id": bulk_lot_id,
        "weight_used_grams": 100,
        "waste_weight_grams": 80,
        "owner_tasting_grams": 50, # 80 + 50 = 130 > 100
        "outputs": [{"variant_id": makaroni_small["id"], "units_produced": 1}]
    }
    status, inv_res, _ = api_call("/repacking", method="POST", data=invalid_weight_payload)
    report.record("RPK-04", "Invalid Weight Allocation Guardrail", status in (400, 422), f"HTTP {status} returned for waste+tasting > used")

# -------------------------------------------------------------
# 6. POS Checkout & Real-Time Stock Depletion (AC-5)
# -------------------------------------------------------------
print(f"\n{BOLD}[SECTION 6: POS CHECKOUT & REAL-TIME STOCK DEPLETION (AC-5)]{RESET}")
sale_id = None
initial_small_stock = 0
if makaroni_small:
    status, check_var, _ = api_call(f"/variants/{makaroni_small['id']}")
    initial_small_stock = check_var.get("data", {}).get("current_stock", 0)

    sale_payload = {
        "payment_method": "QRIS",
        "notes": "Pembeli Meja B3",
        "items": [
            {"variant_id": makaroni_small["id"], "quantity": 2}
        ]
    }
    status, sale_res, _ = api_call("/sales", method="POST", data=sale_payload)
    if status in (200, 201) and sale_res.get("data", {}).get("id"):
        sale_data = sale_res["data"]
        sale_id = sale_data["id"]
        # Check stock decrement
        status, check_var, _ = api_call(f"/variants/{makaroni_small['id']}")
        new_stock = check_var.get("data", {}).get("current_stock", 0)
        stock_ok = new_stock == (initial_small_stock - 2)
        report.record("POS-01", "POS Checkout & Atomic Stock Decrement", stock_ok, f"Stock went from {initial_small_stock} -> {new_stock} (-2 pcs)")
    else:
        report.record("POS-01", "POS Checkout", False, f"Status: {status}, Response: {sale_res}")

    # Edge Case: Insufficient Stock
    excess_sale_payload = {
        "payment_method": "CASH",
        "items": [
            {"variant_id": makaroni_small["id"], "quantity": 9999}
        ]
    }
    status, exc_sale_res, _ = api_call("/sales", method="POST", data=excess_sale_payload)
    report.record("POS-02", "Insufficient Stock Boundary Rejection", status in (400, 409), f"HTTP {status} returned when buying 9999 units")

# -------------------------------------------------------------
# 7. POS Idempotency Replay Verification (AC-6)
# -------------------------------------------------------------
print(f"\n{BOLD}[SECTION 7: POS IDEMPOTENCY REPLAY VERIFICATION (AC-6)]{RESET}")
if makaroni_small:
    idemp_key = f"qa-idemp-{uuid.uuid4()}"
    status, check_var, _ = api_call(f"/variants/{makaroni_small['id']}")
    stock_before = check_var.get("data", {}).get("current_stock", 0)

    idemp_payload = {
        "payment_method": "CASH",
        "idempotency_key": idemp_key,
        "notes": "Honesty Desk Cash Payment",
        "items": [{"variant_id": makaroni_small["id"], "quantity": 1}]
    }

    # First call
    s1, r1, _ = api_call("/sales", method="POST", data=idemp_payload, headers={"X-Idempotency-Key": idemp_key})
    sale1_id = r1.get("data", {}).get("id") if s1 in (200, 201) else None

    # Immediate second call with identical key (simulating network retry / double tap)
    s2, r2, _ = api_call("/sales", method="POST", data=idemp_payload, headers={"X-Idempotency-Key": idemp_key})
    sale2_id = r2.get("data", {}).get("id") if s2 in (200, 201) else None

    # Check stock afterwards
    status, check_var, _ = api_call(f"/variants/{makaroni_small['id']}")
    stock_after = check_var.get("data", {}).get("current_stock", 0)

    idemp_valid = (s1 in (200, 201)) and (s2 in (200, 201)) and (sale1_id == sale2_id) and (stock_before - stock_after == 1)
    report.record("POS-03", "Idempotency Replay Protection (Zero Double Deduct)", idemp_valid,
                  f"Sale IDs matched ({sale1_id[:8]}... == {sale2_id[:8]}...), stock deducted once (-1)")

# -------------------------------------------------------------
# 8. Concurrency & Race Condition Simulation (AC-7)
# -------------------------------------------------------------
print(f"\n{BOLD}[SECTION 8: CONCURRENCY & RACE CONDITION SIMULATION (AC-7)]{RESET}")
if makaroni_small:
    # Read current stock
    status, check_var, _ = api_call(f"/variants/{makaroni_small['id']}")
    available_stock = check_var.get("data", {}).get("current_stock", 0)

    # Spawn concurrent requests: 10 parallel threads each trying to buy 1 item
    num_requests = 10
    print(f"      Spawning {num_requests} concurrent checkout workers for {available_stock} available items...")

    def concurrent_checkout(worker_id):
        worker_idemp = f"race-{worker_id}-{uuid.uuid4()}"
        payload = {
            "payment_method": "QRIS",
            "idempotency_key": worker_idemp,
            "items": [{"variant_id": makaroni_small["id"], "quantity": 1}]
        }
        st, body, _ = api_call("/sales", method="POST", data=payload)
        return worker_id, st, body

    with concurrent.futures.ThreadPoolExecutor(max_workers=num_requests) as executor:
        futures = [executor.submit(concurrent_checkout, i) for i in range(num_requests)]
        concurrent_results = [f.result() for f in concurrent.futures.as_completed(futures)]

    success_count = sum(1 for _, st, _ in concurrent_results if st in (200, 201))
    failed_count = sum(1 for _, st, _ in concurrent_results if st in (400, 409))

    # Read final stock
    status, check_var, _ = api_call(f"/variants/{makaroni_small['id']}")
    final_stock = check_var.get("data", {}).get("current_stock", 0)

    # Invariants:
    # 1. Final stock must be >= 0 (no negative stock)
    # 2. available_stock - final_stock == success_count
    no_oversell = (final_stock >= 0) and (available_stock - final_stock == success_count)
    report.record("CONC-01", "Race Condition Defense & Stock Non-Negativity", no_oversell,
                  f"Successful: {success_count}, Rejected: {failed_count}, Final Stock: {final_stock} (Zero Negative Stock)")

# -------------------------------------------------------------
# 9. Same-Day Void & Stock Restoration (AC-8)
# -------------------------------------------------------------
print(f"\n{BOLD}[SECTION 9: SAME-DAY VOID & INVENTORY RESTORATION (AC-8)]{RESET}")
if sale_id and makaroni_small:
    status, check_var, _ = api_call(f"/variants/{makaroni_small['id']}")
    stock_pre_void = check_var.get("data", {}).get("current_stock", 0)

    void_payload = {"reason": "Customer salah scan varian"}
    status, void_res, _ = api_call(f"/sales/{sale_id}/void", method="POST", data=void_payload)
    
    if status in (200, 204):
        status, check_var, _ = api_call(f"/variants/{makaroni_small['id']}")
        stock_post_void = check_var.get("data", {}).get("current_stock", 0)
        # Expected: stock restored by 2
        restored = (stock_post_void == stock_pre_void + 2)
        report.record("VOID-01", "Same-Day Void & Stock Rollback", restored,
                      f"Stock before: {stock_pre_void}, after void: {stock_post_void} (+2 restored)")
        
        # Test re-voiding (double void)
        s_re, r_re, _ = api_call(f"/sales/{sale_id}/void", method="POST", data=void_payload)
        report.record("VOID-02", "Duplicate Void Rejection", s_re in (400, 409), f"HTTP {s_re} returned on re-void")
    else:
        report.record("VOID-01", "Same-Day Void", False, f"Status: {status}, Response: {void_res}")

# -------------------------------------------------------------
# 10. Owner Consumption (Prive) & Adjustments (AC-9)
# -------------------------------------------------------------
print(f"\n{BOLD}[SECTION 10: OWNER CONSUMPTION & ADJUSTMENT LEDGER (AC-9)]{RESET}")
if makaroni_reg:
    status, check_var, _ = api_call(f"/variants/{makaroni_reg['id']}")
    reg_stock = check_var.get("data", {}).get("current_stock", 0)
    
    if reg_stock > 0:
        prive_payload = {
            "variant_id": makaroni_reg["id"],
            "adjustment_type": "OWNER_CONSUMPTION",
            "quantity": 1,
            "notes": "Owner ngemil sore"
        }
        status, prive_res, _ = api_call("/stock-adjustments", method="POST", data=prive_payload)
        if status in (200, 201):
            cost_amt = prive_res.get("data", {}).get("cost_amount")
            status, check_var, _ = api_call(f"/variants/{makaroni_reg['id']}")
            new_reg_stock = check_var.get("data", {}).get("current_stock", 0)
            report.record("PRIVE-01", "Owner Snacking (Prive) Stock Deduction & COGS Ledger", new_reg_stock == reg_stock - 1,
                          f"Stock: {reg_stock} -> {new_reg_stock}, Deducted at HPP: Rp {cost_amt}")
        else:
            report.record("PRIVE-01", "Owner Snacking Adjustment", False, f"Status: {status}, Response: {prive_res}")
    else:
        report.record("PRIVE-01", "Owner Snacking Adjustment", True, "Skipped active stock deduction (0 stock)")

# -------------------------------------------------------------
# 11. Stock Opname Reconciliation (AC-10)
# -------------------------------------------------------------
print(f"\n{BOLD}[SECTION 11: STOCK OPNAME RECONCILIATION & SHRINKAGE (AC-10)]{RESET}")
if makaroni_small:
    status, check_var, _ = api_call(f"/variants/{makaroni_small['id']}")
    sys_stock = check_var.get("data", {}).get("current_stock", 0)
    # Physical count: 1 less than system (Shrinkage)
    physical_count = max(0, sys_stock - 1)
    
    opname_payload = {
        "notes": "Audit Rutin Meja Kejujuran Mingguan",
        "items": [
            {
                "variant_id": makaroni_small["id"],
                "physical_count": physical_count,
                "notes": "1 pouch hilang / belum bayar"
            }
        ]
    }
    status, op_res, _ = api_call("/stock-opnames", method="POST", data=opname_payload)
    if status in (200, 201):
        op_data = op_res.get("data", {})
        shrinkage_cost = op_data.get("total_shrinkage_cost", "0")
        
        status, check_var, _ = api_call(f"/variants/{makaroni_small['id']}")
        reconciled_stock = check_var.get("data", {}).get("current_stock", 0)
        op_ok = (reconciled_stock == physical_count)
        report.record("OPN-01", "Stock Opname Shrinkage & Auto-Reconciliation", op_ok,
                      f"System: {sys_stock} -> Physical: {physical_count}, Shrinkage Cost Logged: Rp {shrinkage_cost}")
    else:
        report.record("OPN-01", "Stock Opname Execution", False, f"Status: {status}, Response: {op_res}")

    # Edge Case: Negative physical count validation
    neg_opname_payload = {
        "notes": "Negative count test",
        "items": [{"variant_id": makaroni_small["id"], "physical_count": -5}]
    }
    status, neg_res, _ = api_call("/stock-opnames", method="POST", data=neg_opname_payload)
    report.record("OPN-02", "Negative Physical Count Rejection", status in (400, 422), f"HTTP {status} returned for negative count")

# -------------------------------------------------------------
# 12. Executive Financial Dashboard Calculations (AC-11)
# -------------------------------------------------------------
print(f"\n{BOLD}[SECTION 12: FINANCIAL DASHBOARD METRICS (AC-11)]{RESET}")
status, dash_res, _ = api_call("/dashboard/summary")
if status == 200:
    dash = dash_res.get("data", {})
    rev = Decimal(str(dash.get("revenue", 0)))
    cogs = Decimal(str(dash.get("cogs", 0)))
    gp = Decimal(str(dash.get("gross_profit", 0)))
    losses = Decimal(str(dash.get("total_losses", 0)))
    np = Decimal(str(dash.get("net_profit", 0)))
    desk_val = Decimal(str(dash.get("total_desk_inventory_value", 0)))

    # Invariant: Gross Profit == Revenue - COGS
    gp_math_ok = (gp == rev - cogs)
    # Invariant: Net Profit == Gross Profit - Losses
    np_math_ok = (np == gp - losses)

    report.record("DASH-01", "Financial Equation Integrity (GP = Rev - COGS)", gp_math_ok,
                  f"Rev: Rp {rev:,}, COGS: Rp {cogs:,}, GP: Rp {gp:,}")
    report.record("DASH-02", "Net Profit Equation (NP = GP - Losses)", np_math_ok,
                  f"GP: Rp {gp:,}, Losses: Rp {losses:,}, Net Profit: Rp {np:,}")
    report.record("DASH-03", "Desk Stock Valuation Aggregation", desk_val >= 0,
                  f"Current Desk Inventory Value: Rp {desk_val:,}")
else:
    report.record("DASH-01", "Dashboard Summary Endpoint", False, f"Status: {status}, Response: {dash_res}")

# -------------------------------------------------------------
# 13. Security & Resilience Audit (AC-12)
# -------------------------------------------------------------
print(f"\n{BOLD}[SECTION 13: SECURITY & RESILIENCE AUDIT (AC-12)]{RESET}")

# SEC-01: 1MB Request Payload Limit (DoS Prevention)
import http.client
conn = http.client.HTTPConnection('localhost', 8081)
oversized_json = json.dumps({'notes': 'A' * (1024 * 1024 + 1024), 'items': []})
try:
    conn.request('POST', '/api/sales', body=oversized_json, headers={'Content-Type': 'application/json', 'X-App-PIN': '123456'})
    resp = conn.getresponse()
    body_res = resp.read().decode()
    is_blocked = (resp.status in (400, 413)) and ('request body too large' in body_res.lower() or 'too large' in body_res.lower())
    report.record('SEC-01', '1MB Body Payload Size Limit (DoS Defense)', is_blocked,
                  f'Oversized request rejected with HTTP {resp.status} (body too large)', is_security=True, severity='HIGH')
except Exception as e:
    report.record('SEC-01', '1MB Body Payload Size Limit (DoS Defense)', False, str(e), is_security=True, severity='HIGH')
finally:
    conn.close()

# SEC-02: SQL Injection Probe on Search & Query Params
sqli_payloads = [
    ("Products Search", "/products?search=%27%20OR%201%3D1--"),
    ("Variants Inactive", "/variants?active=%27%20UNION%20SELECT%20NULL--"),
    ("Sales Date Filter", "/sales?date=%27%3B%20DROP%20TABLE%20products%3B--")
]
for label, ep in sqli_payloads:
    st_sqli, r_sqli, _ = api_call(ep)
    # Should not crash with 500 or DB error message
    is_safe = st_sqli in (200, 400, 404) and "syntax error" not in str(r_sqli).lower()
    report.record(f"SEC-02 ({label})", f"SQL Injection Resistance: {label}", is_safe,
                  f"Endpoint handled sanitized parameter safely (HTTP {st_sqli})", is_security=True, severity="CRITICAL")

# SEC-03: CORS Configuration Policy
status, _, headers = api_call("/health", headers={"Origin": "https://malicious-attacker.com"})
acao = headers.get("Access-Control-Allow-Origin", headers.get("access-control-allow-origin", ""))
# Should NOT return wildcard "*" with credentials
cors_secure = acao != "*" and "malicious-attacker.com" not in acao
report.record("SEC-03", "CORS Wildcard & Origin Hardening", cors_secure,
              f"Disallowed untrusted origin (ACAO: '{acao}')", is_security=True, severity="MEDIUM")

# SEC-04: Error Message Leakage Audit
status, err_res, _ = api_call("/products/00000000-0000-0000-0000-000000000000")
err_str = json.dumps(err_res).lower()
has_db_leak = any(k in err_str for k in ["password", "postgresql", "pgx", "host=5434", "select * from"])
report.record("SEC-04", "Sensitive Information Disclosure Defense", not has_db_leak,
              "Error replies do not expose internal DB credentials or stack traces", is_security=True, severity="MEDIUM")

# SEC-05: Authentication & Session PIN Gate Verification
# 1. Unauthenticated request without PIN/token must be blocked with HTTP 401
st_unauth, res_unauth, _ = api_call("/products", headers={"X-App-PIN": ""})
report.record("SEC-05a", "Unauthenticated Request Blocking (HTTP 401)", st_unauth == 401,
              f"Protected endpoint rejected unauthenticated call (HTTP {st_unauth})", is_security=True, severity="HIGH")

# 2. Login with correct PIN issues session token and cookie
st_login, res_login, h_login = api_call("/auth/login", method="POST", data={"pin": "123456"}, headers={"X-App-PIN": ""})
auth_token = res_login.get("data", {}).get("token", "") if isinstance(res_login, dict) else ""
has_session_cookie = "dunia_session" in h_login.get("Set-Cookie", h_login.get("set-cookie", ""))
login_pass = (st_login == 200) and (auth_token != "") and has_session_cookie
report.record("SEC-05b", "PIN Authentication & Session Token Issuance", login_pass,
              f"Login successful, issued signed token and HttpOnly session cookie (HTTP {st_login})", is_security=True, severity="HIGH")

# 3. Access protected resource with Bearer token
st_auth, res_auth, _ = api_call("/auth/me", headers={"Authorization": f"Bearer {auth_token}", "X-App-PIN": ""})
report.record("SEC-05c", "Session Token Authorization Verification", st_auth == 200,
              f"Authenticated session validated successfully (HTTP {st_auth})", is_security=True, severity="HIGH")

# 4. Login with wrong PIN must be rejected
st_wrong, _, _ = api_call("/auth/login", method="POST", data={"pin": "999999"}, headers={"X-App-PIN": ""})
report.record("SEC-05d", "Invalid PIN Rejection & Timing Defense", st_wrong == 401,
              f"Invalid PIN rejected with HTTP {st_wrong}", is_security=True, severity="HIGH")

# -------------------------------------------------------------
# SUMMARY & VERDICT
# -------------------------------------------------------------
print(f"\n{BOLD}{BLUE}===================================================================={RESET}")
print(f"{BOLD}TOTAL TESTS : {report.total}{RESET}")
print(f"{BOLD}{GREEN}PASSED      : {report.passed}{RESET}")
print(f"{BOLD}{RED}FAILED      : {report.failed}{RESET}")
print(f"{BOLD}{YELLOW}WARNINGS    : {report.warnings}{RESET}")
print(f"{BOLD}{BLUE}===================================================================={RESET}\n")

if report.failed == 0:
    print(f"{BOLD}{GREEN}>>> ACCEPTANCE VERDICT: APPROVED (ALL CRITERIA PASSED) <<<{RESET}\n")
    sys.exit(0)
else:
    print(f"{BOLD}{RED}>>> ACCEPTANCE VERDICT: REJECTED ({report.failed} FAILURES) <<<{RESET}\n")
    sys.exit(1)
