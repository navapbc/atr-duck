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
            rand_provider_number = random.randint(0, 1000)
            body = {
                "providerNpi": f"NPI/npi-{rand_provider_number:06d}",
                "providerReference": f"Provider/provider-{rand_provider_number:06d}",
                "members": list_of_benes,
            }

            # Don't use PUT; it deletes the list and replaces it
            # This could shrink lists and change some of the evaluation of performance
            # on really alrge lists.
            choice = random.choice(["patch", "delete"])
            if choice == "put":
                method = self.params.session().put
            elif choice == "patch":
                method = self.params.session().patch
            elif choice == "delete":
                method = self.params.session().delete
            else:
                print("no method selected; exiting")
                sys.exit()
            res: requests.Response = method(url,
                                            headers=self.params.headers(
                                                self.key),
                                            json=body,
                                            timeout=len(list_of_benes))

            if res.status_code > 200:
                print("add_or_remove_list failed", res.text)
                sys.exit()

    def preload(self, N, chunksize):
        total = 0
        while total <= N:
            members = [{
                "entity": {
                    "reference": f"Patient/p-{bene:07d}",
                    "display": f"bene-{bene:07d}"
                },
                "period": {
                    "start": "2022-03-03T00:00:00Z",
                    "end": "2025-01-05T00:00:00Z"
                }
            } for bene in range(chunksize)]
            print(f"preloading {total} of {N}")
            url = f'{self.params.base()}/v1/Group/{self.groupId}'
            rand_provider_number = random.randint(0, 1000)
            body = {
                "providerNpi": f"NPI/npi-{rand_provider_number:06d}",
                "providerReference": f"Provider/provider-{rand_provider_number:06d}",
                "members": members,
            }
            method = self.params.session().patch
            res: requests.Response = method(url,
                                            headers=self.params.headers(
                                                self.key),
                                            json=body,
                                            timeout=len(members))
            if res.status_code > 200:
                print("preload failed", res.text)
                sys.exit()
            total += chunksize


def scenario(simparams, scaling):
    ABCD_DAILY_GROUPS = [
        (Group(simparams, f"ABCD-L-{n}"), 100*scaling, 10*scaling)
        for
        n
        in
        range(10)
    ] + [
        (Group(simparams, f"ABCD-XL-1"), 3_000*scaling, 10*scaling),
        (Group(simparams, f"ABCD-XL-2"), 10_000*scaling, 10*scaling)
    ]

    BCDE_MONTHLY_GROUPS = [
        (Group(simparams, f"BCDE-L-{n}"), 1_000*scaling, 10*scaling)
        for
        n
        in
        range(2)
    ]

    BCDE_DAILY_GROUPS = [
        (Group(simparams, f"BCDE-M-{n}"), 100*scaling, 10*scaling)
        for
        n
        in
        range(10)
    ]

    BCDE_HOURLY_GROUPS = [
        (Group(simparams, f"BCDE-S-{n}"), 10*scaling, 1*scaling)
        for
        n
        in
        range(5)
    ]

    BY_THE_MINUTE = [
        (Group(simparams, f"CDEF-S-1"), 10*scaling, 1*scaling)
    ]

    for group in ABCD_DAILY_GROUPS + BCDE_DAILY_GROUPS + BCDE_MONTHLY_GROUPS:
        print(f"preloading {group[0].org}")
        group[0].preload(group[1], group[2])

    return BCDE_MONTHLY_GROUPS, ABCD_DAILY_GROUPS + BCDE_DAILY_GROUPS, BCDE_HOURLY_GROUPS, BY_THE_MINUTE


SCALING_FACTOR = [1, 10, 100, 1000][3]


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

    # monthly, daily, hourly = full_scenario(simparams)
    # scaling can be 1, 10, 100, or 1000.
    # 1000 will give 1-3M member groups, 10K benes loaded at a time.
    monthly, daily, hourly, by_the_minute = scenario(simparams, SCALING_FACTOR)

    for month in range(1, 7):
        # Every month, the big BCDE groups get hit
        for group in monthly:
            group[0].add_or_remove_list(1000, 5000)
        for day in range(1, 31):
            print(f"{month:02d}-{day:02d}")
            # Every day, a lot of lists get hit
            for group in daily:
                group[0].add_or_remove_list(100, 500)
            for hour in range(0, 24):
                print(f"{month:02d}-{day:02d} {hour:02d}:00")
                for group in hourly:
                    group[0].add_or_remove_list(10, 50)
                # for _ in range(60):
                #     for group in by_the_minute:
                #         group[0].add_or_remove()

    wait_for_healthcheck(simparams)

    print("====================")
    print("==     SUCCESS    ==")
    print("====================")


if __name__ in "__main__":
    main()
