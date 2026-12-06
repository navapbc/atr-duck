import requests
import json


class Params:
    def __init__(self, env):
        print(f"Loading params: {env}")
        with open(env, "r") as f:
            self.params = json.load(f)
        self.params["TIMEOUT"] = 60
        self.params["LESS_THAN_BUFFER"] = 10
        self.params["MORE_THAN_BUFFER"] = 10
        # Need to use a session, or requests will run out of sockets.
        self.params["session"] = requests.Session()

    def base(self):
        return f'http://{self.params["ATRDUCK_SERVE_HOST"]}:{self.params["ATRDUCK_SERVE_PORT"]}'

    def headers(self, type):
        # print("getting key for ", type)
        return {
            "x-api-key": self.params[f"ATRDUCK_APIKEY_{type}"]["key"]
        }

    def session(self):
        return self.params["session"]

    def get(self, key):
        return self.params[key]

    def set(self, key, value):
        self.params[key] = value


PARAMS = None
