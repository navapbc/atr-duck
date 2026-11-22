COPY (
    SELECT * FROM lake.member AT (VERSION => $snapshotId)
) TO $exportDestination (FORMAT json)
;

-- , COMPRESSION gzip