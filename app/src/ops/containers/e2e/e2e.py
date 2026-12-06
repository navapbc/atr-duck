import click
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
    name = fake.name()
    name = name.replace(" ", "-")
    return name.lower()


class Group:
    data = {}
    members = []
    groupId = None
    org = None

    def __init__(self, params, org):
        self.params = params
        self.org = org
        self.create_group()
        bene = random_bene_id()
        self.add_member(bene)

    def create_group(self):
        url = f'{self.params.base()}/v1/Group'
        res: requests.Response = self.params.session().post(url,
                                                            headers=self.params.headers(
                                                                self.org),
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
                                                                self.org),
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
                                                                    self.org),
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

    def add_or_remove_list(self, low, high):
        num_benes = random.randint(low, high)
        if len(self.members) < num_benes:
            list_of_benes = []
            for _ in range(low, high):
                id = random_bene_id()
                member = {
                    "entity": {
                        "reference": f"Patient/p-{id}",
                        "display": id
                    },
                    "period": {
                        "start": "2022-03-03T00:00:00Z",
                        "end": "2025-01-05T00:00:00Z"
                    }
                }
                list_of_benes.append(member)
            url = f'{self.params.base()}/v1/Group/{self.groupId}'
            rand_provider_number = random.randint(0, 999999)
            body = {
                "providerNpi": f"NPI/npi-{rand_provider_number:06d}",
                "providerReference": f"Provider/provider-{rand_provider_number:06d}",
                "members": list_of_benes,
            }
            res: requests.Response = self.params.session().put(url,
                                                               headers=self.params.headers(
                                                                   self.org),
                                                               json=body,
                                                               timeout=len(list_of_benes))
            if res.status_code > 200:
                print("add_or_remove_list failed", res.text)
                sys.exit()


@click.command()
@click.option('--env', default="config-local.json", help='Local env')
def main(env):
    # For multiprocessing
    # Becomes global per process
    simparams = params.Params(env)

    wait_for_healthcheck(simparams)
    # Simulate 365 days with three kinds of attribution lists
    # Every second of every hour: 86400 events/day, singleton add/remove
    # Every hour of every day: add/remove 10-20 benes
    # Every day: update a 1000-5000 member list

    ABCD = Group(simparams, "ABCD")
    BCDE = Group(simparams, "BCDE")
    CDEF = Group(simparams, "CDEF")

    for month in range(1, 12):
        for day in range(1, 30):
            print(f"{month:02d}-{day:02d}")
            CDEF.add_or_remove_list(1000, 5000)
            for hour in range(0, 24):
                BCDE.add_or_remove_list(10, 20)
                for minute in range(0, 60):
                    for second in range(0, 2):
                        ABCD.add_or_remove()

    wait_for_healthcheck(simparams)

    print("====================")
    print("==     SUCCESS    ==")
    print("====================")


if __name__ in "__main__":
    main()
