#!/usr/bin/env python3
"""Playback CORS checks against an isolated Nginx listener."""
import http.client
import subprocess
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
PATH = "/storage/v1/object/sign/media-video/00000000-0000-0000-0000-000000000000.mp4"


class PlaybackCORS(unittest.TestCase):
    def test_origin_config_rejects_nginx_injection(self):
        hook = ROOT / "config/nginx/19-configure-playback-cors.sh"
        proc = subprocess.run([
            "docker", "run", "--rm", "--network", "none",
            "-e", "CORS_ALLOWED_ORIGINS=https://app.example;return 200",
            "-v", f"{hook}:/script:ro",
            "--entrypoint", "/bin/sh", "nginx:1.25-alpine", "/script",
        ], capture_output=True, text=True, timeout=15)
        self.assertNotEqual(proc.returncode, 0)

    def test_allowed_denied_and_preflight(self):
        tmp = tempfile.TemporaryDirectory(dir="/var/tmp/opencode")
        self.addCleanup(tmp.cleanup)
        playback = Path(tmp.name) / "playback.conf.template"
        playback.write_text(
            (ROOT / "config/nginx/stage8-media-playback.conf.template").read_text().replace(
                "set $supabase_upstream http://kong:8000;",
                "set $supabase_upstream http://127.0.0.1:8000;",
            )
        )
        upstream = Path(tmp.name) / "stub.conf"
        upstream.write_text(
            'server { listen 8000; location / { add_header Cross-Origin-Resource-Policy same-origin always; '
            'if ($http_range != "") { return 206 "part"; } '
            'return 200 "video"; } }\n'
        )
        cmd = [
            "docker", "run", "-d", "--rm", "-p", "127.0.0.1::8081",
            "--add-host", "backend:127.0.0.1", "--add-host", "kong:127.0.0.1",
            "-e", "API_DOMAIN=localhost", "-e", "MEDIA_PLAYBACK_ENABLED=true",
            "-e", "MEDIA_PLAYBACK_ROUTE_KEY=" + "a" * 64,
            "-e", "CORS_ALLOWED_ORIGINS=https://app.example,http://localhost:3000",
            "-v", f"{ROOT}/config/nginx/nginx.conf.template:/etc/nginx/templates/default.conf.template:ro",
            "-v", f"{playback}:/etc/nginx/templates/stage8-media-playback.conf.template:ro",
            "-v", f"{upstream}:/etc/nginx/conf.d/stub.conf:ro",
        ]
        hook = ROOT / "config/nginx/19-configure-playback-cors.sh"
        if hook.is_file():
            cmd += ["-v", f"{hook}:/docker-entrypoint.d/19-configure-playback-cors.sh:ro"]
        cmd += ["nginx:1.25-alpine"]
        cid = subprocess.run(cmd, check=True, capture_output=True, text=True).stdout.strip()
        try:
            port = int(subprocess.check_output(
                ["docker", "port", cid, "8081/tcp"], text=True).strip().rsplit(":", 1)[1])
            import time
            for attempt in range(40):
                try:
                    conn = http.client.HTTPConnection("127.0.0.1", port, timeout=2)
                    conn.request("OPTIONS", PATH, headers={
                        "Origin": "https://app.example",
                        "Access-Control-Request-Method": "GET",
                        "Access-Control-Request-Headers": "range",
                    })
                    response = conn.getresponse()
                    response.read()
                    break
                except OSError:
                    if attempt == 39:
                        raise
                    time.sleep(.1)
            self.assertEqual(response.status, 204)
            self.assertEqual(response.getheader("Access-Control-Allow-Origin"), "https://app.example")
            self.assertIn("Origin", response.getheader("Vary", ""))
            conn.close()
            conn = http.client.HTTPConnection("127.0.0.1", port, timeout=2)
            conn.request("OPTIONS", PATH, headers={
                "Origin": "https://evil.example",
                "Access-Control-Request-Method": "GET",
            })
            response = conn.getresponse()
            response.read()
            self.assertNotEqual(response.status, 204)
            self.assertIsNone(response.getheader("Access-Control-Allow-Origin"))
            conn.close()
            conn = http.client.HTTPConnection("127.0.0.1", port, timeout=2)
            conn.request("OPTIONS", PATH, headers={
                "Origin": "https://app.example",
                "Access-Control-Request-Method": "GET",
                "Access-Control-Request-Headers": "authorization",
            })
            response = conn.getresponse()
            response.read()
            self.assertNotEqual(response.status, 204)
            conn.close()
            conn = http.client.HTTPConnection("127.0.0.1", port, timeout=2)
            conn.request("GET", PATH, headers={"Origin": "http://localhost:3000"})
            response = conn.getresponse()
            response.read()
            self.assertEqual(response.status, 400)  # Missing token remains forbidden.
            self.assertEqual(response.getheader("Access-Control-Allow-Origin"), "http://localhost:3000")
            self.assertEqual(response.getheader("Cross-Origin-Resource-Policy"), "cross-origin")
            self.assertIn("Content-Range", response.getheader("Access-Control-Expose-Headers"))
            conn.close()
            for range_header, status in ((None, 200), ("bytes=0-3", 206)):
                conn = http.client.HTTPConnection("127.0.0.1", port, timeout=2)
                headers = {"Origin": "https://app.example"}
                if range_header:
                    headers["Range"] = range_header
                conn.request("GET", PATH + "?token=aaa.bbb.ccc", headers=headers)
                response = conn.getresponse()
                response.read()
                self.assertEqual(response.status, status)
                self.assertEqual(response.getheader("Access-Control-Allow-Origin"), "https://app.example")
                self.assertEqual(response.headers.get_all("Cross-Origin-Resource-Policy"), ["cross-origin"])
                conn.close()
            conn = http.client.HTTPConnection("127.0.0.1", port, timeout=2)
            conn.request("GET", PATH + "?token=aaa.bbb.ccc", headers={"Range": "bytes=0-3"})
            response = conn.getresponse()
            response.read()
            self.assertEqual(response.status, 206)
            self.assertEqual(response.getheader("Cross-Origin-Resource-Policy"), "cross-origin")
            self.assertIsNone(response.getheader("Access-Control-Allow-Origin"))
            conn.close()
            conn = http.client.HTTPConnection("127.0.0.1", port, timeout=2)
            conn.request("GET", "/unrelated")
            response = conn.getresponse()
            response.read()
            self.assertEqual(response.status, 404)
            self.assertIsNone(response.getheader("Cross-Origin-Resource-Policy"))
            conn.close()
        finally:
            subprocess.run(["docker", "rm", "-f", cid], stdout=subprocess.DEVNULL, check=False)
