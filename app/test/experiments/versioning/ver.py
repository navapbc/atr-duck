import duckdb
from faker import Faker
from pathlib import Path
import random

fake = Faker()


def random_bene_id():
    name = fake.name()
    name = name.replace(" ", "-")
    return name.lower()


benes = []


def init_benes(N, choices):
    global benes
    for i in range(N):
        benes.append((random_bene_id(), random.choice(choices),))


def generate_benes(N, choices):
    global benes
    generated = []
    for i in range(N):
        generated.append((random.choice(benes), random.choice(choices),))
    return generated


ddl = """
CREATE SEQUENCE IF NOT EXISTS atr_id START 1;
CREATE TABLE IF NOT EXISTS attribution (
    row_id INTEGER PRIMARY KEY DEFAULT nextval('atr_id'),
    inserted DATETIME DEFAULT now(),
    bene TEXT
);
CREATE SEQUENCE IF NOT EXISTS ver_id START 1;
CREATE TYPE IF NOT EXISTS EDIT_ACTION AS ENUM ('A', 'R');
CREATE TABLE IF NOT EXISTS versioning (
    row_id INTEGER PRIMARY KEY DEFAULT nextval('ver_id'),
    inserted DATETIME DEFAULT now(),
    bene_id INTEGER REFERENCES attribution(row_id),
    action EDIT_ACTION NOT NULL
)
"""

insert_bene = """
BEGIN TRANSACTION;
WITH new_atr_row AS (
    INSERT INTO attribution (bene) VALUES ('{}') RETURNING row_id
)
INSERT INTO versioning (bene_id, action) SELECT row_id, '{}' FROM new_atr_row;
COMMIT;
"""

gen_bene = """
BEGIN TRANSACTION;
    SELECT CASE 
        WHEN '{}' = 'A' THEN 
                WITH new_atr_row AS (
                    INSERT INTO attribution (bene) VALUES ('{}') RETURNING row_id
                )
                INSERT INTO versioning (bene_id, action) SELECT row_id, '{}' FROM new_atr_row;
        WHEN '{}' = 'R' THEN
                INSERT INTO versioning (bene_id, action) 
                    (SELECT row_id FROM attribution WHERE bene = '{}'), 'R';
        END;
COMMIT;
"""


def main():
    global benes
    Path("db").mkdir(parents=True, exist_ok=True)
    con = duckdb.connect("db/ver.duckdb")
    con.sql(ddl)
    init_benes(1000, ["A"])
    cursor = con.cursor()
    print(benes)
    for b in benes:
        cursor.execute(insert_bene.format(b[0], b[1]))
    # Now, create some benes who might be removed or doubly added
    gen = generate_benes(1000, ["A", "R"])
    for b in gen:
        cursor.execute(gen_bene.format(b[1], b[0], b[1], b[1], b[0]))
    cursor.close()
    con.close()


if __name__ in "__main__":
    main()
