COPY (
        SELECT * 
        FROM lake.member AT (VERSION => $snapshotId)
        WHERE
            groupId = $groupId
    ) TO '{{_exportDestination}}' (FORMAT json)
;

-- , COMPRESSION gzip