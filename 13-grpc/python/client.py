# 13-grpc/python client: call the server using the SAME generated stubs.
#
# Run (with the server up):  python client.py
import asyncio

import grpc
import vm_pb2
import vm_pb2_grpc


async def main():
    # async with closes the channel cleanly; insecure = no TLS, local dev only.
    async with grpc.aio.insecure_channel("localhost:50051") as channel:
        stub = vm_pb2_grpc.VMServiceStub(channel)

        created = await stub.CreateVM(vm_pb2.CreateVMRequest(name="cache", vcpus=3))
        print(f"created: {created.id} ({created.name}, {created.vcpus} vcpus)")

        got = await stub.GetVM(vm_pb2.GetVMRequest(id=created.id))
        print(f"fetched back: {got.name}")


if __name__ == "__main__":
    asyncio.run(main())
