import logging
import grpc
from django.http import HttpResponse
from django.shortcuts import render
from .api.client import roll_die

log = logging.getLogger(__name__)
ICONS = ["?", "⚀", "⚁", "⚂", "⚃", "⚄", "⚅"]
DIRECT = "127.0.0.1:8443"
PROXY = "127.0.0.1:9445"

def index(request):
    first = second = 0
    error = ""
    if request.method == "POST":
        try:
            first, second = roll_die(DIRECT), roll_die(PROXY)
        except (grpc.RpcError, OSError, ValueError):
            log.exception("Dice RPC failed")
            error = "Ошибка обращения к серверу. Проверьте службы и сертификаты."
    return render(request, "index.html", {
        "first": ICONS[first], "second": ICONS[second], "error": error,
        "sign": "=" if first == second else "<" if first < second else ">",
    }, status=502 if error else 200)

def endpoint(request, address):
    try:
        return HttpResponse(f"Value: {roll_die(address)}")
    except (grpc.RpcError, OSError, ValueError):
        log.exception("Dice RPC failed")
        return HttpResponse("RPC unavailable", status=502)

def direct(request):
    return endpoint(request, DIRECT)

def nginx(request):
    return endpoint(request, PROXY)
