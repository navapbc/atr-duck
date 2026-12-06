INSERT INTO lake.member (
  keyId, 
  groupId, 
  memberId, 
  memberName,
  patientReference,
  providerReference,
  periodStart,
  periodEnd
) VALUES (
  $keyId,
  $groupId,
  $memberId,
  $memberName,
  $patientReference,
  $providerReference,
  $periodStart,
  $periodEnd
);
INSERT INTO lake.attribution
  (keyId, appId, groupId, memberId)
  VALUES 
  ($keyId, $appId, $groupId, $memberId);
