DELETE FROM lake.attribution
WHERE 
    appId = $appId
    AND
    groupId = $groupId
    AND
    memberId IN ({{manyMemberIds}})

  -- ($keyId, $appId, $groupId, $memberId);
