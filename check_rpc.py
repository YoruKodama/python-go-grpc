"""Integration checks: both paths work, anonymous calls are rejected."""
import grpc
from client.api.client import roll_die
for address in ("127.0.0.1:8443", "127.0.0.1:9445"):
    values = [roll_die(address) for _ in range(20)]
    assert all(1 <= value <= 6 for value in values)
    print(address, "20 authenticated calls passed:", values)
    try:
        roll_die(address, identity=False)
    except grpc.RpcError as exc:
        print(address, "anonymous call rejected:", exc.code().name)
    else:
        raise AssertionError("mTLS did not reject anonymous client")
