# duck-atr

A spike for a shared attribution service.


## architecture

This spike explores a lakehouse architecture built on [DuckLake](https://ducklake.select/). 

* An API service running on ECS
* Two [S3 Filesystems](https://aws.amazon.com/s3/features/files/) mounted to the service:
  * One serves as the [filestore](https://ducklake.select/docs/stable/duckdb/usage/choosing_storage) for the lakehouse. DuckLake writes the attribution data to [parquet](https://parquet.apache.org/) files at this path.
  * The other serves as an export destination for serving asynchronous bulk data delivery.
* A Postgres/Aurora database as the [catalog](https://ducklake.select/docs/stable/duckdb/usage/choosing_a_catalog_database) for the lake 

It is possible for DuckLake to mount and write to S3 directly; we choose to use S3 Files as an abstraction to keep credentials in the OpenTofu/AWS layer, and not have to pass them through to the lakehouse engine.



```mermaid
---
config:
  theme: dark
---
architecture-beta
    service client(server)[Client]
    
    group api(cloud)[ATR]
    
    service alb(server)[ALB] in api

    service server(server)[Server] in api
    service catalog(database)[Catalog] in api
    
    service db(database)[DuckLake] in api
    service lake(internet)[Lake S3F] in api
    service export(internet)[Export S3F] in api
    
    group storage(cloud)[Buckets]
    
    service bucket1(disk)[Lake Bucket] in storage
    service bucket2(disk)[Export Bucket] in storage

    client:R -- L:alb
    alb:B -- T:server
    db:T -- B:catalog

    server:R -- L:db
    lake:T -- B:db
    db:L -- R:export
    export:R -- L:bucket2

    lake:R -- L:bucket1

    align column alb server
    align row client alb


    align row db export
    align row server db
    
    align row lake bucket1
    
    align column db lake
    align row lake bucket1
    align row export bucket2
```

## attribution lifecycle

The [DaVinci ATR IG](https://build.fhir.org/ig/HL7/davinci-atr/) implies short-lived attribution lists: two risk-based providers negotiate (adding/removing) from a list, finalize, and are done. A shared attribution service has long-lived lists that are regularly updated (hourly, daily, monthly, quarterly...) and might never be "final" in the sense of the IG.

For this reason, we assume clarifications/extensions to the IG will need to be made for our use case. 

```mermaid
stateDiagram-v2
    direction LR
    [*] --> Open: create
    Open --> Open : add, remove
    Open --> Archived : ⏱️, archive
    Final --> Open: ∅
    Open --> Final : export, confirm, status
    Final --> Archived : ⏱️, archive
```

| Endpoint | Verb | Action | Begin state | End state |
| -------- | ---- | ------ | ----------- | --------- |
| /Group   | POST | create | Start       | Open      |
| /$member-add | POST | add one member | Open | Open |
| /$member-remove | POST | remove one member | Open | Open |
| /Group/[id] | [PATCH](https://hl7.org/fhir/R4/fhirpatch.html) | add, remove multiple members | Open | Open |
| /$attribution-status | GET | check individual bene list membership | Open | Final | 
| /$confirm-attribution-list | POST | versions a list | Open | Final |
| /Group/[id]/$export | GET | export list | Open | Final |
| *none* | *none* | return to open state | Final | Open |
| /Group/$archive | POST | archive list | Open/Version | Archived | 

This spike explores a continuous model of attribution list management. Put another way, we assume that a list, once created, is *alwyas open for editing*. This stance allows us to avoid race hazards and other failure modes that are common to all multi-writer/multi-reader systems.

**A list is first created**. The IG assumes a Producer creates the list, perhaps within their own system. A shared attribution service moves the list(s) out of either the Producer or Consumer system, meaning that a list Producer must have a way of creating a list via API. We use an empty POST on a `/Group` resource, and the service will return a new, unique Group id.

**We then add and remove from that list**. We can do this via the Da Vinci ATR methods `$member-add` and `$member-remove` (for singleton additions), or we can use a FHIRPatch operation to bulk add/remove from the list.

**Status requests effectively finalize the list**. Finalizing a list versions it, effectively "freezing" the state of the list for all time. We provide the status of the beneficiary based on that frozen list, and can therefore support investigation and inquiry as to the result of that status request for the full HIPAA-compliance lifecycle.

**Confirming a list is an act of versioning**. The `$confirm-attribution-list` action does not close a list in this model. It *does* version the list, acknowleging that a Producer has declared the current state of the list to be final in some way. This act of versioning becomes part of the edit history/record of the list's evolution.

**Export requests finalize (version) the liist**. A Group export finalizes/versions the list, and the export takes place against the state of the list at that moment in time. In this way, it is possible to answer the question of what beneficiaries were on an attribution list at the time of export. Further, we can answer that question for the entire HIPAA-compliant information retention timeline; an investigation or inquiry four years after an export can be investigated just as easily as an export made three hours prior.

**Finalization does not lock a list.** Retrieving membership status and exporting a list marks a version in the lifecycle of a list, but does not prevent further edits. With the correct architecture and database design, this is an instantaneous operation (computer scientists would say `O(1)`). We use the null transition (∅) to indicate that a "final" snapshot immediately transitions a list back to the *open* state.

**Lists can be archived**. The Da Vinci IG does not describe or otherwise account for long data lifecycles. It may be that a list that has seen neither edit nor export for more than (180, 360) days must be removed from access for reasons of data protection. Archiving a list is proposed as an action that might happen automatically on a clock (⏱️), or it may be initiated intentionally by both Producers and Administrators of the shared service. We imagine that archived lists can still be identified (by list id) by Producers and Consumers, but the contents of those listes are only accessible to the owner of the shared attribution service.

## running the service

`atr-duck` is written in Golang. Debug configuration is provided for VS Code; it should be possible to press `F5` and run the service directly in a debug configuration.

A Bruno collection is provided for all actions. This can either be executed via the CLI, or via a VS Code extension.

`make test` runs a series of unit and end-to-end tests. End-to-end tests are authentic in that the service is instantiated and calls are made as if a full HTTP client were engaging with the attribution service. This allows for authentic (continuous) concurrent and parallel testing of the read/write aspects of the model.


