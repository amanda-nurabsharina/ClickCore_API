const express = require("express");
const cors = require("cors");

const app = express();
app.use(cors());
app.use(express.json());

const PORT = process.env.PORT || 5001;
const INTERNAL_TOKEN = process.env.WA_GATEWAY_TOKEN || "";

// Simple internal auth guard (service should not be exposed publicly on Easypanel)
app.use((req, res, next) => {
  if (req.path === "/health") return next();
  if (INTERNAL_TOKEN && req.headers["x-internal-token"] !== INTERNAL_TOKEN) {
    return res.status(401).json({ success: false, message: "unauthorized" });
  }
  next();
});

app.get("/health", (_req, res) => {
  res.json({ success: true, service: "clickcore-wa-gateway", multi_tenant: true });
});

// Phase 2/3: per-tenant Baileys session manager under ./sessions/tenant_<id>
app.get("/sessions/:tenantId/status", (req, res) => {
  res.json({
    success: true,
    tenant_id: req.params.tenantId,
    status: "not_initialized",
  });
});

app.listen(PORT, () => {
  console.log(`ClickCore WA Gateway listening on :${PORT}`);
});
