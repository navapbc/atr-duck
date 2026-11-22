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
)