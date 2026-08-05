#!/usr/bin/env python3

import json
import os
import subprocess
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


CONVERSATION_ID = "688b5fd843b48d40ac0c9f01"
RECORD_ID = "688b60b943b48d40ac0c9f02"


class MockAPIHandler(BaseHTTPRequestHandler):
    send_count = 0
    requested_paths = []

    def log_message(self, _format, *_args):
        return

    def send_json(self, value, status=200):
        body = json.dumps(value).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        self.requested_paths.append(self.path)
        if self.path == "/ping":
            self.send_response(204)
            self.end_headers()
            return
        if self.path.startswith("/v1/account/login/tenants?mobile="):
            self.send_json({"tenants": [{"id": "tenant-1", "name": "Test Tenant"}]})
            return
        self.send_json({"code": 404, "message": "not found"}, 404)

    def do_POST(self):
        self.requested_paths.append(self.path)
        content_length = int(self.headers.get("Content-Length", "0"))
        payload = json.loads(self.rfile.read(content_length) or b"{}")

        if self.path == "/v1/account/login/verify-code":
            if payload.get("mobile") != "17761257515" or payload.get("verifyCode") != "6389":
                self.send_json({"code": 400, "message": "unexpected credentials"}, 400)
                return
            self.send_json(
                {
                    "loginContext": {
                        "tenant": {"id": "tenant-1", "name": "Test Tenant"},
                        "authorization": {
                            "tokenType": "Bearer",
                            "accessToken": "mock-access-token",
                        },
                    }
                }
            )
            return

        if self.headers.get("Authorization") != "Bearer mock-access-token":
            self.send_json({"code": 401, "message": "unauthorized"}, 401)
            return
        if self.path == "/v1/conversations/list":
            if payload.get("agentId") != "agent-1":
                self.send_json({"code": 400, "message": "unexpected agentId"}, 400)
                return
            self.send_json(
                {
                    "items": [],
                    "pagination": {"page": 1, "pageSize": 20, "count": 0, "totalPage": 0},
                }
            )
            return
        if self.path == "/v1/conversations/messages/send":
            if (
                payload.get("agentId") != "agent-1"
                or "conversationId" in payload
                or "title" in payload
            ):
                self.send_json({"code": 400, "message": "unexpected send payload"}, 400)
                return
            self.__class__.send_count += 1
            self.send_json(
                {
                    "conversation": {"id": CONVERSATION_ID},
                    "record": {"id": RECORD_ID},
                }
            )
            return
        if self.path == "/v1/conversations/messages/history":
            self.send_json({"items": [{"id": RECORD_ID}], "hasMore": False})
            return
        self.send_json({"code": 404, "message": "not found"}, 404)


class APITestFlowTest(unittest.TestCase):
    def setUp(self):
        MockAPIHandler.send_count = 0
        MockAPIHandler.requested_paths = []
        self.server = ThreadingHTTPServer(("127.0.0.1", 0), MockAPIHandler)
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()

    def tearDown(self):
        self.server.shutdown()
        self.server.server_close()
        self.thread.join()

    def test_complete_flow_skips_sending_verification_code(self):
        script = Path(__file__).with_name("test_api_flow.py")
        env = os.environ.copy()
        env["BASE_URL"] = f"http://127.0.0.1:{self.server.server_port}"
        env["AGENT_ID"] = "agent-1"
        result = subprocess.run(
            [str(script)],
            capture_output=True,
            check=False,
            env=env,
            text=True,
        )

        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("PASS: API flow completed successfully", result.stdout)
        self.assertEqual(MockAPIHandler.send_count, 2)
        self.assertNotIn(
            "/v1/account/mobile/verify-code/send",
            MockAPIHandler.requested_paths,
        )


if __name__ == "__main__":
    unittest.main()
