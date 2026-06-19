# 13-grpc/python server: implement VMService from ../proto/vm.proto.
#
# First generate the Python stubs (run from this directory):
#   python -m grpc_tools.protoc -I ../proto --python_out=. --grpc_python_out=. \
#          ../proto/vm.proto
# That writes vm_pb2.py (messages) + vm_pb2_grpc.py (service base + client stub).
#
# You subclass the generated VMServiceServicer and implement each RPC. grpc.aio is
# the async server, a natural fit alongside async FastAPI services.
#
# Run:  python server.py
import asyncio

import grpc
import vm_pb2
import vm_pb2_grpc


class VMService(vm_pb2_grpc.VMServiceServicer):
    def __init__(self) -> None:
        self._vms = {"vm-1": vm_pb2.VM(id="vm-1", name="web", vcpus=2)}

    async def CreateVM(self, request, context):
        # context.abort raises with a gRPC status code (the cross-language status).
        if not request.name:
            await context.abort(grpc.StatusCode.INVALID_ARGUMENT, "name is required")
        if request.vcpus < 1:
            await context.abort(grpc.StatusCode.INVALID_ARGUMENT, "vcpus must be >= 1")

        vm = vm_pb2.VM(id=f"vm-{len(self._vms) + 1}", name=request.name, vcpus=request.vcpus)
        self._vms[vm.id] = vm
        return vm

    async def GetVM(self, request, context):
        vm = self._vms.get(request.id)
        if vm is None:
            await context.abort(grpc.StatusCode.NOT_FOUND, "vm not found")
        return vm


async def serve():
    server = grpc.aio.server()
    vm_pb2_grpc.add_VMServiceServicer_to_server(VMService(), server)
    server.add_insecure_port("[::]:50051")  # no TLS: local dev only
    await server.start()
    print("gRPC server on :50051")
    await server.wait_for_termination()


if __name__ == "__main__":
    asyncio.run(serve())
