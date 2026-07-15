# ParrotPanel API specification

## List of all API endpoints

```
POST /auth/register
POST /auth/login

PUT /container/{container}
DELETE /container/{container}
GET /container/{container}
GET /container

POST /container/{container}/start
POST /container/{container}/stop
POST /container/{container}/restart
POST /container/{container}/kill

GET /container/{container}/logs
POST /container/{container}/command

PUT /container/{container}/port/{port}
PUT /container/{container}/port
GET /container/{container}/port/{port}
DELETE /container/{container}/port/{port}
GET /container/{container}/port
PUT /container/{container}/port/primary/{port}

GET /container/{container}/stats

GET /container/{container}/file/list
GET /container/{container}/file/read
POST /container/{container}/file/write
POST /container/{container}/file/move
POST /container/{container}/file/copy
DELETE /container/{container}/file/delete
POST /container/{container}/file/compress
POST /container/{container}/file/decompress
GET /container/{container}/file/download

POST /container/{container}/backup/create
POST /container/{container}/backup/{backup}/restore
DELETE /container/{container}/backup/{backup}

GET /container/{container}/startup/command
POST /container/{container}/startup/command
GET /container/{container}/startup/image
POST /container/{container}/startup/image

GET /container/{container}/limit/cpu
POST /container/{container}/limit/cpu
GET /container/{container}/limit/memory
POST /container/{container}/limit/memory
GET /container/{container}/limit/disk
POST /container/{container}/limit/disk
```

---

## POST /auth/register

Request body parameters:

* `Username` (string): The unique username for the new user account.
* `Email` (string): The unique email address for the user account.
* `Password` (string): The cleartext password to be securely hashed by the backend.
* `FirstName` (string): The first name of the user.
* `LastName` (string): The last name of the user.

Response body parameters:

* `Id` (string): The unique internal UUID assigned to the new user.
* `Username` (string): The registered username.
* `Email` (string): The registered email address.
* `Role` (string): The system role assigned to the user (defaults to `user`).
* `CreatedAt` (string): ISO-8601 timestamp of when the user account was created.

Permissions required:

* None (Public endpoint, subject to global panel registration config toggle).

---

## POST /auth/login

Request body parameters:

* `UsernameOrEmail` (string): The username or email address associated with the account.
* `Password` (string): The cleartext account password.
* `TotpCode` (string, optional): A 6-digit Time-based One-Time Password token if Two-Factor Authentication is active.

Response body parameters:

* `Token` (string): The bearer token (JWT) to include in subsequent request headers.
* `ExpiresAt` (string): ISO-8601 timestamp indicating when the token becomes invalid.
* `User`:
* `Id` (string): The user's UUID.
* `Username` (string): The user's username.



Permissions required:

* None (Public endpoint).

---

## PUT /container/{container}

Request body parameters:

* `Name` (string): The user-friendly name given to the container. This is **not** the same as its ID.
* `NodeId` (string): The unique internal identifier of the target daemon node hosting the instance.
* `RestartOnExit` (object):
* `Enabled` (boolean): True if the container should restart upon crashing or exiting abnormally.
* `MaxRetries` (integer): The number of times the container should attempt to restart before giving up if it encounters subsequent errors.


* `Startup` (object):
* `Image` (string): The Docker/Podman container image registry string to build or deploy with.
* `Command` (string): The raw system entrypoint or executable string executed on boot.


* `Environment` (object): A key-value pair map representing container environment variables.
* `ResourceLimits` (object):
* `CpuLimit` (integer): The maximum percentage of CPU power allowed (e.g., 200 represents 2 full CPU cores).
* `MemoryLimit` (integer): The maximum RAM ceiling in megabytes before trigger-happy OOM kills take effect.
* `DiskLimit` (integer): Dedicated absolute disk quota space in megabytes.



Response body parameters:

* `Id` (string): The identifier for the container; should be used in any future requests sent.
* `Name` (string): The user-friendly name given to the container. This is **not** the same as its ID.
* `Identifier` (string): An isolated, short 8-character string for client console interactions.
* `Status` (string): Current application status lifecycle indicator (e.g., `installing`, `offline`).
* `CreatedAt` (string): ISO-8601 creation timestamp tracking metadata.

Permissions required:

* `container.create`

---

## DELETE /container/{container}

Request body parameters:

* None.

Query parameters:

* `Force` (boolean, optional): If set to true, forcefully terminates running instances before purging assets.

Response body parameters:

* None (Returns HTTP `204 No Content` upon clean removal).

Permissions required:

* `container.delete`

---

## GET /container/{container}

Request body parameters:

* None.

Response body parameters:

* `Id` (string): The primary identifier for the container.
* `Name` (string): The user-friendly label name.
* `Identifier` (string): The short unique routing string.
* `NodeId` (string): UUID tracking the node environment.
* `Status` (string): Current operational tracking status state.
* `Startup` (object):
* `Image` (string): The image string attached.
* `Command` (string): The explicit run execution command.


* `ResourceLimits` (object):
* `CpuLimit` (integer): Registered maximum core threshold limit.
* `MemoryLimit` (integer): Assigned RAM limit.
* `DiskLimit` (integer): Assigned disk capacity limit.



Permissions required:

* `container.read`

---

## GET /container

Request body parameters:

* None.

Query parameters:

* `Page` (integer, optional): Current pagination viewing offset index.
* `PerPage` (integer, optional): Resource list limit payload volume density modifier.

Response body parameters:

* `Data` (array of objects): List of all accessible container schema summaries matching individual `GET /container/{container}` representations.
* `Meta` (object):
* `CurrentPage` (integer): Current structural view index offset.
* `TotalPages` (integer): Absolute layout split volume metric mapping count.
* `TotalRecords` (integer): Sum quantity of containers found.



Permissions required:

* Valid session signature token (Results are automatically scoped and filtered to owned/shared configurations).

---

## POST /container/{container}/start

Request body parameters:

* None.

Response body parameters:

* None (Returns HTTP `204 No Content`).

Permissions required:

* `container.power.start`

---

## POST /container/{container}/stop

Request body parameters:

* None.

Response body parameters:

* None (Returns HTTP `204 No Content`).

Permissions required:

* `container.power.stop`

---

## POST /container/{container}/restart

Request body parameters:

* None.

Response body parameters:

* None (Returns HTTP `204 No Content`).

Permissions required:

* `container.power.restart`

---

## POST /container/{container}/kill

Request body parameters:

* None.

Response body parameters:

* None (Returns HTTP `204 No Content`).

Permissions required:

* `container.power.kill`

---

## GET /container/{container}/logs

Request body parameters:

* None.

Query parameters:

* `Lines` (integer, optional): The exact quantity of line records to stream out from the standard logging ring-buffer (defaults to 100, maximum 1000).

Response body parameters:

* `Logs` (array of strings): Chronologically sorted entries capturing standard output and error output arrays.

Permissions required:

* `container.console.read`

---

## POST /container/{container}/command

Request body parameters:

* `Command` (string): The raw instruction string forwarded directly to the execution shell layer or system process stream.

Response body parameters:

* None (Returns HTTP `204 No Content`).

Permissions required:

* `container.console.write`

---

## PUT /container/{container}/port/{port}

Request body parameters:

* None.

Response body parameters:

* `Id` (string): Unique UUID identification string mapping the interface allocation.
* `Ip` (string): The public/private interface address attached to the virtual network structure.
* `Port` (integer): The explicitly requested port number successfully binded.
* `IsPrimary` (boolean): Flag setting tracking whether this network configuration represents the primary container socket destination.

Permissions required:

* `container.network.write` (Typically locked exclusively to admin configurations).

---

## PUT /container/{container}/port

Request body parameters:

* None.

Response body parameters:

* `Id` (string): Unique UUID validation string mapping the newly selected node port allocation.
* `Ip` (string): Internal or external access routing interface string.
* `Port` (integer): The dynamically provisioned application port index extracted randomly from the safe node resource mapping context pool.
* `IsPrimary` (boolean): Default assignment mapping configuration setting status indicator.

Permissions required:

* `container.network.write`

---

## GET /container/{container}/port/{port}

Request body parameters:

* None.

Response body parameters:

* `Id` (string): Unique validation ID string mapping this port context entry.
* `Ip` (string): Interface hosting address string.
* `Port` (integer): Numerical validation mapping port value.
* `IsPrimary` (boolean): Mapping context relationship priority designation flag.

Permissions required:

* `container.network.read`

---

## DELETE /container/{container}/port/{port}

Request body parameters:

* None.

Response body parameters:

* None (Returns HTTP `204 No Content`).

Permissions required:

* `container.network.write`

---

## GET /container/{container}/port

Request body parameters:

* None.

Response body parameters:

* `Allocations` (array of objects):
* `Id` (string): Individual allocation registry string identifier.
* `Ip` (string): Destination network node mapping layer.
* `Port` (integer): Port index integer context value.
* `IsPrimary` (boolean): Priority lifecycle configuration indicator flag.



Permissions required:

* `container.network.read`

---

## PUT /container/{container}/port/primary/{port}

Request body parameters:

* None.

Response body parameters:

* `Id` (string): Identity identifier validation string tracking the specific port modification target.
* `Ip` (string): Bound system route location string address.
* `Port` (integer): Numerical configuration port routing context index.
* `IsPrimary` (boolean): Will consistently evaluate as `true` confirming state mutation execution.

Permissions required:

* `container.network.write`

---

## GET /container/{container}/stats

Request body parameters:

* None.

Response body parameters:

* `State` (string): Precise lifecycle context performance tracking state indicator (e.g., `running`, `offline`).
* `CpuAbsolute` (float): Live compute environment consumption load scalar metric.
* `MemoryBytes` (integer): Raw current active memory load calculation expressed in absolute bytes.
* `MemoryLimitBytes` (integer): Total absolute boundary layout memory threshold context value.
* `NetworkRxBytes` (integer): Total incoming network metric capture tracking accumulator value.
* `NetworkTxBytes` (integer): Total output volume payload network metrics tracker interface.
* `DiskBytes` (integer): Storage usage metrics mapping value.
* `Uptime` (integer): Total process durability counter length calculated in milliseconds.

Permissions required:

* `container.stats.read`

---

## GET /container/{container}/file/list

Request body parameters:

* None.

Query parameters:

* `Path` (string, optional): Context layout folder lookups directory path (defaults to path root `/`).

Response body parameters:

* `Files` (array of objects):
* `Name` (string): Absolute file namespace string label.
* `Mode` (string): Standard Unix POSIX permission octal structure (e.g., `0644`).
* `Size` (integer): Data storage mass expressed in bytes.
* `IsFile` (boolean): Flag evaluating asset profile type validation.
* `IsDirectory` (boolean): Folder layout directory match confirmation boolean tracker.
* `MimeType` (string): Data contents formatting index mapping.
* `ModifiedAt` (string): ISO-8601 file writing context trace history signature.



Permissions required:

* `container.files.read`

---

## GET /container/{container}/file/read

Request body parameters:

* None.

Query parameters:

* `Path` (string): Explicit destination target storage object context path lookup parameter required.

Response body parameters:

* Raw file stream sequence text payload formatting string contents (Returns content directly under corresponding raw MIME type schemas).

Permissions required:

* `container.files.read`

---

## POST /container/{container}/file/write

Request body parameters:

* `Path` (string): Target destination relative data write track file location destination path.
* `Content` (string): Plain text configuration parameters payload string to embed or write over.

Response body parameters:

* None (Returns HTTP `204 No Content`).

Permissions required:

* `container.files.write`

---

## POST /container/{container}/file/move

Request body parameters:

* `SourcePath` (string): Starting file tree location target path identity mapping parameter.
* `DestinationPath` (string): Intended layout location context rename or directory reposition tracking pathway target.

Response body parameters:

* None (Returns HTTP `204 No Content`).

Permissions required:

* `container.files.write`

---

## POST /container/{container}/file/copy

Request body parameters:

* `SourcePath` (string): Target configuration origin directory lookup context marker.
* `DestinationPath` (string): Intended clone file asset mapping node path structure output sequence.

Response body parameters:

* None (Returns HTTP `204 No Content`).

Permissions required:

* `container.files.write`

---

## DELETE /container/{container}/file/delete

Request body parameters:

* None.

Query parameters:

* `Path` (string): Specific single file asset or folder workspace location context designated for removal.

Response body parameters:

* None (Returns HTTP `204 No Content`).

Permissions required:

* `container.files.delete`

---

## POST /container/{container}/file/compress

Request body parameters:

* `SourcePath` (string): Origin layout asset directory folder or individual item workspace directory target context.
* `Format` (string): Intended archiving compression wrapper methodology mapping (e.g., `tar.gz`, `zip`).

Response body parameters:

* `JobId` (string): Unique asynchronous worker pipeline tracing verification ticket context ID.

Permissions required:

* `container.files.write`

---

## POST /container/{container}/file/decompress

Request body parameters:

* `ArchivePath` (string): Relative target path location mapping to an existing system container archive asset.
* `DestinationPath` (string): System working target layout output profile extraction workspace location indicator.

Response body parameters:

* `JobId` (string): Validation workflow context index string mapping background system tasks tracking.

Permissions required:

* `container.files.write`

---

## GET /container/{container}/file/download`

Request body parameters:

* None.

Query parameters:

* `Path` (string): Explicit path mapping destination linking to target file to be fetched.

Response body parameters:

* `DownloadUrl` (string): Short-lived tokenized presigned URL structure created to perform direct high-speed HTTP asset delivery transfers bypassing master panel authorization tracking filters.

Permissions required:

* `container.files.read`

---

## POST /container/{container}/backup/create

Request body parameters:

* `Name` (string, optional): Customizable structural name context metadata tracing string override field label.
* `IgnoredFiles` (array of strings, optional): Global pattern-matching text string array defining assets excluded from archive construction blocks.

Response body parameters:

* `Id` (string): Unique tracking execution string identifying the newly requested backup container record.
* `Checksum` (string): Initial placeholder or finalized SHA-256 data confirmation hash.
* `IsSuccessful` (boolean): Evaluation state indicating construction pipeline sequence stability status.
* `CreatedAt` (string): ISO-8601 creation timeline tracking stamp marker.

Permissions required:

* `container.backups.write`

---

## POST /container/{container}/backup/{backup}/restore

Request body parameters:

* `TruncateExisting` (boolean): Flag verifying whether current active workspace data structures must be systematically wiped before extraction routines initiate.

Response body parameters:

* None (Returns HTTP `202 Accepted` indicating execution stack handoff state).

Permissions required:

* `container.backups.restore`

---

## DELETE /container/{container}/backup/{backup}

Request body parameters:

* None.

Response body parameters:

* None (Returns HTTP `204 No Content`).

Permissions required:

* `container.backups.delete`

---

## GET /container/{container}/startup/command

Request body parameters:

* None.

Response body parameters:

* `Command` (string): The active string format structure representing the system binary startup script line parameters.

Permissions required:

* `container.startup.read`

---

## POST /container/{container}/startup/command

Request body parameters:

* `Command` (string): The modified command instruction block meant to control future image runtime execution sequences.

Response body parameters:

* `Command` (string): The verified post-mutation active script command parameters line configuration settings.

Permissions required:

* `container.startup.write`

---

## GET /container/{container}/startup/image

Request body parameters:

* None.

Response body parameters:

* `Image` (string): Docker Hub or other engine registry path pointer string specifying environment setup images.

Permissions required:

* `container.startup.read`

---

## POST /container/{container}/startup/image

Request body parameters:

* `Image` (string): The updated deployment environment target container registry image namespace selection string block.

Response body parameters:

* `Image` (string): The newly evaluated active system deployment environment standard runtime layout layer indicator pointer string.

Permissions required:

* `container.startup.write`

---

## GET /container/{container}/limit/cpu

Request body parameters:

* None.

Response body parameters:

* `CpuLimit` (integer): Current runtime processing limit threshold metric mapping percentage value indicator.

Permissions required:

* `container.limits.read`

---

## POST /container/{container}/limit/cpu

Request body parameters:

* `CpuLimit` (integer): Core constraints mutation limit parameter percentage setting value (e.g., `400` enforces limit capping to exactly 4 distinct system processing threads).

Response body parameters:

* `CpuLimit` (integer): The newly applied engine configuration execution context limits ceiling value.

Permissions required:

* `container.limits.write`

---

## GET /container/{container}/limit/memory

Request body parameters:

* None.

Response body parameters:

* `MemoryLimit` (integer): Active RAM constraint parameters payload ceiling expressed as absolute scale Megabytes value metrics.

Permissions required:

* `container.limits.read`

---

## POST /container/{container}/limit/memory

Request body parameters:

* `MemoryLimit` (integer): Megabytes configuration input mapping variable determining maximum resource threshold density values for target configuration limits.

Response body parameters:

* `MemoryLimit` (integer): Confirmed platform application limit monitoring baseline configuration value.

Permissions required:

* `container.limits.write`

---

## GET /container/{container}/limit/disk

Request body parameters:

* None.

Response body parameters:

* `DiskLimit` (integer): Assigned storage environment file capacity block density bounds metrics calculation mapping parameter expressed in Megabytes units.

Permissions required:

* `container.limits.read`

---

## POST /container/{container}/limit/disk

Request body parameters:

* `DiskLimit` (integer): Adjusted maximum allowed volume sizing payload threshold allocation data index written in Megabyte values.

Response body parameters:

* `DiskLimit` (integer): Active runtime file system operational boundaries configuration parameters context limit tracking constraint integer value.

Permissions required:

* `container.limits.write`

