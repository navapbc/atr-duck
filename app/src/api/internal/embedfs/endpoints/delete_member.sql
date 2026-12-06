-- https://build.fhir.org/ig/HL7/davinci-atr/OperationDefinition-member-remove.html#introduction
-- memberId only: Removes all attributions for the Member specified by the MemberId
-- memberId + providerNpi: Removes all attributions for the combination of Member and Provider specified
-- patientReference: Removes all attributions for the Member
-- patientReference + providerReference: Removes all attributions for the combination of Member and Provider specified
-- patientReference + providerReference + coverageReference: Removes the attribution for the combination of Member and Provider and Coverage resources
-- ;

DELETE FROM lake.attribution 
WHERE
  groupId = $groupId
  AND
  memberId = $memberId
;

-- DELETE FROM lake.member 
-- WHERE
--   groupId = $groupId
--   AND
--   (
--     (
--       (LEN($memberId) > 0)
--       AND 
--       memberId = $memberId
--     )
--     OR
--     (
--       ( (LEN($memberId) > 0) AND (LEN($providerNpi) > 0)) 
--       AND 
--       (memberId = $memberId AND providerNpi = $providerNpi)
--     )
--     OR
--       (
--         (LEN($patientReference) > 0)
--         AND
--         (patientReference = $patientReference)
--       )
--     OR
--       (
--         ((LEN($patientReference) > 0) AND (LEN($providerReference) > 0))
--         AND
--         (patientReference = $patientReference AND providerReference = $providerReference)
--       )
--   )
-- ;