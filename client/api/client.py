from pathlib import Path
import grpc
from . import api_pb2, api_pb2_grpc

BASE = Path(__file__).resolve().parents[2]

def roll_die(address, identity=True):
    root = (BASE / "certs/ca.pem").read_bytes()
    key = (BASE / "certs/client-key.pem").read_bytes() if identity else None
    cert = (BASE / "certs/client.pem").read_bytes() if identity else None
    credentials = grpc.ssl_channel_credentials(root, key, cert)
    with grpc.secure_channel(address, credentials) as channel:
        stub = api_pb2_grpc.DiceServiceStub(channel)
        value = stub.RollDie(api_pb2.RollDieRequest(), timeout=5).value
    if not 1 <= value <= 6:
        raise ValueError("Invalid dice response")
    return value
