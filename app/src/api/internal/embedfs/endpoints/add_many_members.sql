INSERT INTO lake.member (
  keyId, 
  groupId, 
  memberId, 
  memberName,
  patientReference,
  providerReference,
  periodStart,
  periodEnd
) VALUES {{manyMembers}};

--   $keyId,
--   $groupId,
--   $memberId,
--   $memberName,
--   $patientReference,
--   $providerReference,
--   $periodStart,
--   $periodEnd

INSERT INTO lake.attribution
  (keyId, appId, groupId, memberId)
  VALUES 
  {{manyAttributions}}
  -- ($keyId, $appId, $groupId, $memberId);
