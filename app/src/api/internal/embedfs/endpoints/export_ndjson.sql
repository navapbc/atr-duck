COPY (
    SELECT * FROM lake.attribution AT (VERSION => $snapshotId)
) TO $exportDestination (FORMAT json)
;

-- , COMPRESSION gzip