INSERT INTO lake.attribution (
  keyId, 
  groupId, 
  memberId, 
  patientReference,
  providerReference,
  attributionPeriod
) VALUES (
  $keyId,
  $groupId,
  $memberId,
  $patientReference,
  $providerReference,
  $attributionPeriod
)