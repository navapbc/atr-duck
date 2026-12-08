import click
from more_itertools import batched

import sys
from pathlib import Path
import random
import requests
from tests import (
    params,
    wait_for_healthcheck,

)

from faker import Faker

fake = Faker()


def random_date():
    return fake.date_between()


def random_bene_id():
    # name = fake.name()
    # name = name.replace(" ", "-")
    # return name.lower()
    return f"-42{random.randint(0, 30_000_000):08d}"


class Group:
    data = {}
    members = []
    groupId = None
    org = None
    key = None

    def __init__(self, params, org):
        print(f"init {org}")
        self.params = params
        self.org = org
        for key in ["ABCD", "BCDE", "CDEF"]:
            if key in org:
                self.key = key
        print(f"key: {self.key}")
        self.create_group()
        bene = random_bene_id()
        self.add_member(bene)

    def create_group(self):
        url = f'{self.params.base()}/v1/Group'
        res: requests.Response = self.params.session().post(url,
                                                            headers=self.params.headers(
                                                                self.key),
                                                            json={
                                                                "group_name": self.org,
                                                            },
                                                            timeout=self.params.get("TIMEOUT"))
        if res.status_code > 200:
            print("create_group failed", res.text)
            sys.exit()
        else:
            j = res.json()
            self.groupId = j["body"]["groupId"]
            print("initialized as groupId: ", self.groupId)

    def add_member(self, bene):
        self.members.append(bene)
        url = f'{self.params.base()}/v1/Group/{self.groupId}/$member-add'
        body = {
            "memberId": bene,
        }
        res: requests.Response = self.params.session().post(url,
                                                            headers=self.params.headers(
                                                                self.key),
                                                            json=body,
                                                            timeout=self.params.get("TIMEOUT"))
        if res.status_code > 200:
            print("add_member failed", res.text)
            sys.exit()

    def remove_member(self, bene):
        if bene in self.members:
            self.members.remove(bene)
            url = f'{self.params.base()}/v1/Group/{self.groupId}/$member-remove'
            body = {
                "memberId": bene,
            }
            res: requests.Response = self.params.session().post(url,
                                                                headers=self.params.headers(
                                                                    self.key),
                                                                json=body,
                                                                timeout=self.params.get("TIMEOUT"))
            if res.status_code > 200:
                print("remove_member failed", res.text)
                sys.exit()

    def add_or_remove(self):
        bene = random_bene_id()
        if random.choice(["add", "remove"]) == "add":
            self.add_member(bene)
        else:
            if len(self.members) > 0:
                bene = random.choice(self.members)
                self.remove_member(bene)


SCALING_FACTOR = [1, 10, 100, 1000][3]


@click.command()
@click.option('--env', default="config-local.json", help='Local env')
def main(env):
    # For multiprocessing
    # Becomes global per process
    simparams = params.Params(env)

    wait_for_healthcheck(simparams)
    GROUPS = [
        Group(simparams, "ABCD-singletons"),
        Group(simparams, "BCDE-singletons"),
        Group(simparams, "CDEF-singletons")
    ]
    for month in range(1, 3):
        for day in range(1, 31):
            print(f"{month:02d}-{day:02d}")
            # Every day, a lot of lists get hit
            for hour in range(0, 24):
                print(f"{month:02d}-{day:02d} {hour:02d}:00")
                for _ in range(60):
                    for group in GROUPS:
                        group.add_or_remove()

    wait_for_healthcheck(simparams)

    print("====================")
    print("==     SUCCESS    ==")
    print("====================")


if __name__ in "__main__":
    main()
