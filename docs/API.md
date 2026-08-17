# API 文档

## 通用说明
- Base URL: `http://localhost:8080`
- 响应格式：JSON，错误统一为 `{"error": "..."}`
- 分页参数：`page`、`page_size`

## 端点列表

### 健康检查
- `GET /healthz`

### 冻存盒
- `GET /api/boxes?page=1&page_size=20`
- `POST /api/boxes`  body: {barcode, name, position, capacity}
- `PUT /api/boxes/{id}` body: {position}

### 样本管
- `GET /api/tubes?box_id=1`
- `POST /api/tubes` body: {barcode, box_id, sample_name, volume_ml}

### 转运箱
- `GET /api/transports?page=1&page_size=20`
- `POST /api/transports` body: {barcode, route_plan, planned_duration_min, box_ids}
- `PATCH /api/transports/{id}` body: {status}

### 温度记录
- `POST /api/temperatures` body: {transport_box_id, logger_id, temp}

### 交接单
- `POST /api/handovers` body: {sheet_no, transport_box_id, from_party, to_party}

### 查询
- `GET /api/query/overtemp-summary`
- `GET /api/query/overdue-transports`

### 审计
- `GET /api/audit?entity_type=&page=1&page_size=20`

## 前端页面
访问根路径 `/` 加载业务操作页面。
