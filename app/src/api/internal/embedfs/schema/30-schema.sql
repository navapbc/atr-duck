
CREATE TABLE IF NOT EXISTS lake.attribution 
    (
        keyId TEXT NOT NULL,
        groupId TEXT NOT NULL,
        memberId TEXT,
        providerNpi TEXT,
        patientReference TEXT,
        providerReference TEXT,
        attributionPeriod TEXT
    );


