
CREATE TABLE IF NOT EXISTS lake.member 
    (
        keyId TEXT NOT NULL,
        groupId TEXT NOT NULL,
        memberId TEXT,
        memberName TEXT,
        providerNpi TEXT,
        patientReference TEXT,
        providerReference TEXT,
        periodStart DATE,
        periodEnd DATE
    );

-- FIXME: can we use DATE instead of DATETIME here?
-- it is 2x the storage for DATETIME


