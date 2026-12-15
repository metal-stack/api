"""Tests for the TLS options of the generated Client.

The test server only completes the TLS handshake and closes the connection afterwards, which is sufficient to
verify whether the client accepts the server certificate.
"""

import shutil
import socket
import ssl
import subprocess
import threading

import pytest

from metalstack.api.v2 import version_pb2
from metalstack.client.client import Client


def _openssl(*args, cwd):
    subprocess.run(["openssl", *args], cwd=cwd, check=True, capture_output=True)


@pytest.fixture(scope="module")
def pki(tmp_path_factory):
    """creates a private CA and a server certificate for localhost signed by it."""
    if shutil.which("openssl") is None:
        pytest.skip("openssl is required to create test certificates")

    d = tmp_path_factory.mktemp("pki")
    _openssl("req", "-x509", "-newkey", "rsa:2048", "-nodes", "-keyout", "ca.key", "-out", "ca.pem",
             "-days", "1", "-subj", "/CN=test-ca", cwd=d)
    _openssl("req", "-newkey", "rsa:2048", "-nodes", "-keyout", "server.key", "-out", "server.csr",
             "-subj", "/CN=localhost", cwd=d)
    (d / "ext.cnf").write_text("subjectAltName=DNS:localhost\n")
    _openssl("x509", "-req", "-in", "server.csr", "-CA", "ca.pem", "-CAkey", "ca.key", "-CAcreateserial",
             "-out", "server.pem", "-days", "1", "-extfile", "ext.cnf", cwd=d)

    return d


@pytest.fixture
def tls_server(pki):
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    ctx.load_cert_chain(pki / "server.pem", pki / "server.key")
    ctx.set_alpn_protocols(["h2"])

    sock = socket.create_server(("127.0.0.1", 0))
    sock.settimeout(0.2)
    stop = threading.Event()

    def serve():
        while not stop.is_set():
            try:
                conn, _ = sock.accept()
            except (socket.timeout, OSError):
                continue
            try:
                with ctx.wrap_socket(conn, server_side=True):
                    pass
            except (ssl.SSLError, OSError):
                # the client rejected the certificate
                pass

    thread = threading.Thread(target=serve, daemon=True)
    thread.start()

    yield "https://localhost:%d" % sock.getsockname()[1]

    stop.set()
    thread.join()
    sock.close()


def _call(client):
    with pytest.raises(Exception) as e:
        client.apiv2().version().get(request=version_pb2.VersionServiceGetRequest())
    return str(e.value)


def test_unknown_ca_is_rejected(tls_server):
    error = _call(Client(baseurl=tls_server))

    assert "UnknownIssuer" in error


def test_custom_ca_is_accepted(tls_server, pki):
    error = _call(Client(baseurl=tls_server, tls_ca_cert=(pki / "ca.pem").read_bytes()))

    # the handshake succeeds, the request fails afterwards because the server closes the connection
    assert "certificate" not in error.lower()
    assert "UnknownIssuer" not in error
