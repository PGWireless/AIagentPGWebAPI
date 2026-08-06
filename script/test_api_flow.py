#!/usr/bin/env python3

import json
import os
import sys
import time
import uuid
from typing import Any, Dict, Optional
from urllib.error import HTTPError, URLError
from urllib.parse import quote
from urllib.request import Request, urlopen


BASE_URL = os.environ.get("BASE_URL", "http://localhost:8000").rstrip("/")
MOBILE = "17761257515"
VERIFY_CODE = "6389"
COUNTRY_CODE = "86"
TENANT_ID = os.environ.get("TENANT_ID", "").strip()
AGENT_ID = os.environ.get("AGENT_ID", "employee-assistant").strip()
TEST_MESSAGE = os.environ.get("TEST_MESSAGE", "API flow test message")
HTTP_TIMEOUT = float(os.environ.get("HTTP_TIMEOUT", "15"))
RUN_ID = f"api-flow-{time.strftime('%Y%m%d%H%M%S')}-{uuid.uuid4().hex[:8]}"


class FlowError(Exception):
    pass


def failure_detail(body: bytes) -> str:
    try:
        response = json.loads(body.decode("utf-8"))
    except (UnicodeDecodeError, json.JSONDecodeError):
        return "response body is not valid JSON"
    if isinstance(response, dict):
        return json.dumps(
            {"code": response.get("code"), "message": response.get("message")},
            ensure_ascii=False,
        )
    return "response body is not a JSON object"


def request_json(
    label: str,
    method: str,
    path: str,
    expected_status: int,
    payload: Optional[Dict[str, Any]] = None,
    access_token: str = "",
) -> Optional[Dict[str, Any]]:
    headers = {
        "Accept": "application/json",
        "User-Agent": "smart-photo-studio-api-flow/1.0",
        "X-Request-Id": f"{RUN_ID}-{uuid.uuid4().hex[:8]}",
    }
    data = None
    if payload is not None:
        headers["Content-Type"] = "application/json"
        data = json.dumps(payload, ensure_ascii=False).encode("utf-8")
    if access_token:
        headers["Authorization"] = f"Bearer {access_token}"

    print(f"RUN : {label}")
    req = Request(BASE_URL + path, data=data, headers=headers, method=method)
    try:
        with urlopen(req, timeout=HTTP_TIMEOUT) as response:
            status = response.status
            body = response.read()
    except HTTPError as error:
        body = error.read()
        raise FlowError(
            f"{label} returned HTTP {error.code}, expected {expected_status}: "
            f"{failure_detail(body)}"
        ) from error
    except (URLError, TimeoutError) as error:
        reason = getattr(error, "reason", str(error))
        raise FlowError(f"{label} request failed: {reason}") from error

    if status != expected_status:
        raise FlowError(
            f"{label} returned HTTP {status}, expected {expected_status}: "
            f"{failure_detail(body)}"
        )
    print(f"PASS: {label} (HTTP {status})")

    if not body:
        return None
    try:
        result = json.loads(body.decode("utf-8"))
    except (UnicodeDecodeError, json.JSONDecodeError) as error:
        raise FlowError(f"{label} response is not valid JSON") from error
    if not isinstance(result, dict):
        raise FlowError(f"{label} response is not a JSON object")
    return result


def require(condition: bool, message: str) -> None:
    if not condition:
        raise FlowError(message)


def run_flow() -> None:
    print(f"API flow target: {BASE_URL}")
    print("SMS verification-code sending is skipped.")
    require(bool(AGENT_ID), "AGENT_ID is required")

    request_json("health check", "GET", "/ping", 204)

    tenants_response = request_json(
        "list login tenants",
        "GET",
        f"/v1/account/login/tenants?mobile={quote(MOBILE)}",
        200,
    )
    require(tenants_response is not None, "tenant response is empty")
    tenants = tenants_response.get("tenants")
    require(isinstance(tenants, list), "tenant response does not contain a tenants array")

    tenant_id = TENANT_ID
    if not tenant_id and tenants:
        first_tenant = tenants[0]
        if isinstance(first_tenant, dict):
            tenant_id = str(first_tenant.get("id", "")).strip()
    require(bool(tenant_id), "no login tenant is available")
    require(
        any(isinstance(item, dict) and item.get("id") == tenant_id for item in tenants),
        "TENANT_ID is not present in the login tenant list",
    )
    print(f"INFO: selected tenant: {tenant_id}")

    login_response = request_json(
        "login with fixed verification code",
        "POST",
        "/v1/account/login/verify-code",
        200,
        {
            "mobile": MOBILE,
            "cc": COUNTRY_CODE,
            "verifyCode": VERIFY_CODE,
            "tenantID": tenant_id,
        },
    )
    require(login_response is not None, "login response is empty")
    login_context = login_response.get("loginContext")
    require(isinstance(login_context, dict), "login response does not contain loginContext")
    authorization = login_context.get("authorization")
    require(isinstance(authorization, dict), "login response does not contain authorization")
    require(authorization.get("tokenType") == "Bearer", "login tokenType is not Bearer")
    access_token = authorization.get("accessToken")
    require(
        isinstance(access_token, str) and bool(access_token),
        "login response does not contain an access token",
    )
    selected_tenant = login_context.get("tenant")
    require(
        isinstance(selected_tenant, dict) and selected_tenant.get("id") == tenant_id,
        "login response selected an unexpected tenant",
    )
    print("INFO: login succeeded; access token is hidden")

    conversations_response = request_json(
        "list active conversations",
        "POST",
        "/v1/conversations/list",
        200,
        {"page": 1, "pageSize": 20, "status": "active", "agentId": AGENT_ID},
        access_token,
    )
    require(conversations_response is not None, "conversation list response is empty")
    conversations = conversations_response.get("items")
    require(isinstance(conversations, list), "conversation list does not contain an items array")
    require(
        isinstance(conversations_response.get("pagination"), dict),
        "conversation list does not contain pagination",
    )
    print(f"INFO: active conversations: {len(conversations)}")

    idempotency_key = f"{RUN_ID}-message"
    print(f"INFO: idempotency_key: {idempotency_key}")
    # idempotency_key = f"idempotency_key-message"
    send_payload = {
        "content": {
            "contentType": "text",
            "text": TEST_MESSAGE,
            "attachments": [],
        },
        "idempotencyKey": idempotency_key,
        "agentId": AGENT_ID,
    }
    send_response = request_json(
        "create conversation and send message",
        "POST",
        "/v1/conversations/messages/send",
        200,
        send_payload,
        access_token,
    )
    require(send_response is not None, "send response is empty")
    conversation = send_response.get("conversation")
    record = send_response.get("record")
    require(isinstance(conversation, dict), "send response does not contain a conversation")
    require(isinstance(record, dict), "send response does not contain a record")
    conversation_id = conversation.get("id")
    record_id = record.get("id")
    require(
        isinstance(conversation_id, str)
        and len(conversation_id) == 24
        and all(character in "0123456789abcdefABCDEF" for character in conversation_id),
        "send response does not contain a valid conversation ID",
    )
    require(isinstance(record_id, str) and bool(record_id), "send response has no record ID")
    print(f"INFO: created conversation: {conversation_id}")

    retry_response = request_json(
        "retry message with the same idempotency key",
        "POST",
        "/v1/conversations/messages/send",
        200,
        send_payload,
        access_token,
    )
    require(retry_response is not None, "idempotent retry response is empty")
    retry_conversation = retry_response.get("conversation")
    retry_record = retry_response.get("record")
    require(
        isinstance(retry_conversation, dict)
        and retry_conversation.get("id") == conversation_id,
        "idempotent retry returned a different conversation",
    )
    require(
        isinstance(retry_record, dict) and retry_record.get("id") == record_id,
        "idempotent retry returned a different record",
    )
    print("PASS: idempotency returned the original conversation and record")

    history_response = request_json(
        "list conversation history",
        "POST",
        "/v1/conversations/messages/history",
        200,
        {"conversationId": conversation_id, "beforeSequence": 0, "limit": 50},
        access_token,
    )
    require(history_response is not None, "history response is empty")
    history = history_response.get("items")
    require(isinstance(history, list), "history response does not contain an items array")
    require(
        any(isinstance(item, dict) and item.get("id") == record_id for item in history),
        "created record is absent from conversation history",
    )

    print("PASS: API flow completed successfully")


if __name__ == "__main__":
    try:
        run_flow()
    except (FlowError, ValueError) as error:
        print(f"FAIL: {error}", file=sys.stderr)
        sys.exit(1)
