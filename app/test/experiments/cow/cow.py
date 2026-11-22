import duckdb
from faker import Faker
import time

fake = Faker()


def random_date():
    return fake.date_between()


def random_bene_id():
    name = fake.name()
    name = name.replace(" ", "-")
    return name.lower()


def insert_many(con, n, version):
    res = con.sql(f"""
                 INSERT INTO attribution (bene_id)
                 FROM
                 (SELECT
                    random_bene_id() AS bid,
                 FROM generate_series(1, {n}) s(i))
                 """)
    return res


def get_prev_scenario(con):
    csr = con.cursor()
    res = csr.execute(f"""
                 SELECT name FROM scenario_list() ORDER BY scenario_id DESC LIMIT 1;
                 """)
    v = res.fetchone()
    csr.close()
    return v[0] if v is not None else None


def main():
    # create a connection to a file called 'file.db'
    con = duckdb.connect("db/cow.duckdb")
    # create a table and load data into it
    con.sql("""
            CREATE SEQUENCE IF NOT EXISTS atr_id START 1;
            CREATE TABLE IF NOT EXISTS attribution (
                row_id INTEGER PRIMARY KEY DEFAULT nextval('atr_id'),
                inserted DATETIME DEFAULT now(),
                bene_id TEXT
            )
            """)

    # query the table
    con.table("attribution").show()
    con.create_function("random_bene_id",
                        random_bene_id,
                        [],
                        "VARCHAR",
                        type="native",
                        side_effects=True)
    con.sql("""
            INSTALL anofox_scenario FROM community;
            LOAD anofox_scenario;
            SET datazoo_banner=false;
            """)

    for i in range(5):
        # prev_scenario = get_prev_scenario(con)
        print("version and insert")
        current_seconds = int(time.time())
        version = f"v{current_seconds}"
        con.sql(f"""
                CALL scenario_create('{version}', mode := 'materialized');
                -- ATTACH '{version}' as {version} (TYPE scenario);
                CALL scenario_freeze('{version}');
                """)
        insert_many(con, 10, version)
        # version the table
        print("sleeping")
        time.sleep(1)

    # explicitly close the connection
    # writes the DB, closes the WAL
    con.close()


if __name__ in "__main__":
    main()
