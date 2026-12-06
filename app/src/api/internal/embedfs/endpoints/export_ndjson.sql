COPY (
        SELECT * 
        FROM lake.attribution AT (VERSION => $snapshotId)
        WHERE
            groupId = $groupId
    ) TO '{{_exportDestination}}' (FORMAT json)
;

-- , COMPRESSION gzip