"""Combine generated service documents for the Swagger reverse proxy."""

import json
import sys
from pathlib import Path


def add_operations(document, service, service_spec):
    for path, methods in service_spec["paths"].items():
        for method, operation in methods.items():
            operation["tags"] = [service.capitalize()]
            if service == "ticket" or service == "booking" and path.startswith("/orders"):
                operation["security"] = [{"UserID": []}]
                operation["responses"]["401"] = {"description": "Требуется X-User-ID"}

            if (method, path) in (("post", "/events"), ("post", "/orders")):
                created = operation["responses"].pop("200")
                created["description"] = "Ресурс создан"
                operation["responses"]["201"] = created

            if (method, path) in (("post", "/orders"), ("post", "/orders/{id}/pay")):
                operation["responses"]["409"] = {"description": "Место занято или бронь истекла"}

            if path == "/tickets/{id}/qr":
                operation["produces"] = ["image/png"]
                operation["responses"]["200"] = {
                    "description": "Изображение QR-кода",
                    "schema": {"type": "file"},
                }

            if path == "/tickets/verify":
                operation["parameters"].append({
                    "name": "X-Role", "in": "header", "required": True,
                    "type": "string", "enum": ["verifier"], "default": "verifier",
                })
                operation["responses"]["403"] = {"description": "Требуется роль verifier"}
                operation["responses"]["409"] = {"description": "Билет уже использован"}

        document["paths"][f"/{service}{path}"] = methods


def use_json_numbers(value):
    # The gateway uses Go JSON encoding for the existing REST number fields.
    if isinstance(value, dict):
        if value.get("type") == "string" and value.get("format") in {"int64", "uint64"}:
            value["type"] = "integer"
        for child in value.values():
            use_json_numbers(child)
    elif isinstance(value, list):
        for child in value:
            use_json_numbers(child)


source, output = map(Path, sys.argv[1:])
document = {
    "swagger": "2.0",
    "info": {"title": "ticketOrderer REST API", "version": "1.0.0"},
    "consumes": ["application/json"],
    "produces": ["application/json"],
    "securityDefinitions": {
        "UserID": {"type": "apiKey", "in": "header", "name": "X-User-ID",
                   "description": "Положительный ID тестового пользователя, например 42."}
    },
    "paths": {},
    "definitions": {},
}
for service in ("catalog", "booking", "ticket"):
    service_spec = json.loads((source / f"{service}_api/{service}.swagger.json").read_text())
    add_operations(document, service, service_spec)
    for name, definition in service_spec["definitions"].items():
        existing = document["definitions"].setdefault(name, definition)
        if existing != definition:
            raise ValueError(f"Conflicting Swagger definitions for {name}")

banner = "Создай мероприятие, забронируй место, оплати заказ и получи QR-билет."
document["info"]["description"] = banner
document["definitions"]["v1CreateEventRequest"]["example"] = {
    "name": "Концерт",
    "event_date": "2027-03-20T19:00:00+05:00",
    "seats": [{"sector": "A", "row_num": 1, "seat_num": 1, "price_kopecks": 150000}],
}
document["definitions"]["v1ReserveRequest"]["example"] = {"event_id": 1, "seat_id": 1}
document["definitions"]["v1VerifyRequest"]["example"] = {
    "event_id": 1, "qr_uuid": "00000000-0000-0000-0000-000000000001"
}
use_json_numbers(document)
output.write_text(json.dumps(document, indent=2, ensure_ascii=False) + "\n")
