# Monitoring the Fleet: SafelyYou Coding Challenge

This repository documents two attempts at a solution for SafelyYou's coding challenge: **Monitoring the Fleet**

## Installation

All these solution need is an installation of Golang. The specific version used to test these solutions was v1.26.3, but any version >= 1.22 should be fine. 

To run the application, all you need to do is navigate to the appropriate directory of the solution and run the following command in your terminal:

`go run main.go`

This will print to the terminal console that the server application is running on the designated port. From there, you can call the API endpoints using `curl` or Postman, or use the supplied device simulator to simulate requests to the API.


## Solution

### First Attempt

In this version of the solution, there is no separation of concerns - everything is defined within the main.go file. Additionally, the API makes use of two global variables: the map `devices`, which is a map of the DeviceMetrics struct, and `mut`, which is a mutex for locking/unlocking access to the map.

Before starting listening and serving requests on the selected port, the API reads the list of device ID from the included `devices.csv` file. For each device ID found within the CSV file, a corresponding entry within the `devices` map is created with a value of type `DeviceMetrics`. `DeviceMetrics` is a struct that holds 5 fields:

- `FirstHeartbeat` - timestamp of the first heartbeat
- `LastHeartbeat` - timestamp of the last heartbeat
- `HeartbeatCount` - total number of heartbeats sent
- `UploadTimes` - integer array of all upload times sent
- `UploadTimesSum` - sum of all upload times within the `UploadTimes` array

After initializing the map, the endpoint functions are mapped to the specific endpoints, and the server listens and serves on the designated endpoints. The server also sets up `loggingMiddleware` just to have some basic logging on which endpoints are accessed and what their methods were.

Each POST endpoint handler functions similarly. Both handlers have a corresponding struct type to parse the request body. These types are:

- `handleHeartbeatPost` - `HeartbeatPostBody`
- `handleStatsPost` - `StatsPostBody`

For each endpoint, there's an initial check to make sure that the request body matches the expected value. If the request body is a mismatch (or otherwise fails to decode the incoming request body), the server returns an `StatusInternalServerError` code and response. `handleHeartbeatPost` has an additional check for the check for the request body, ensuring that the timestamp received can be parsed. If not, it responds with another `StatusInternalServerError` code.

Otherwise, each handler then checks the `device_id` for existence within the map, returning a `StatusNotFound` code if it doesn't exist. Before accessing the `devices` map, each handler acquires the Lock to prevent other requests from accessing the map concurrently. If the `device_id` is found within the map, then each of the handlers perform their associated functions:

- `handleHeartbeatPost` - Checks if the `FirstHeartbeat` is the zero value. If so, update `FirstHeartbeat` with the received timestamp. Then `LastHeartbeat` is updated with the received timestamp and `HeartbeatCount` is incremented by 1. Then the new value of `device` is written to the map.

- `handleStatsPost` - appends the received `UploadTime` to `UploadTimes` array, and increments the `UploadTimesSum` by the received `UploadTime`. The new value of `device` is then written to the map, and the handler returns `StatusNoContent`.

Each handler then releases the Lock at this point. It is important to note that the aforementioned check for existence within the map is handled in two separate `if` conditionals instead of 1 `if-else` conditional. This is intentional. By having two separate conditionals, `mut.Unlock` can be called inbetween, ensuring that the lock is always released regardless of whether the `device_id` is within the map. This prevents the handlers from causing a deadlock within the server and avoids having to write `mut.Unlock` explicitly in two different places. 

For `handleStatsGet`, it starts by immediately checking the `devices` map for existence of `device_id`, returning `StatusNotFound` if it doesn't. Before accessing the map, the handler obtains the `mut.RLock`. This Lock will allow for concurrent reads, but not for writes. This Lock is also released immediately after accessing the map. The handler then gets calculates `totalMintues`, the amount of time that has passed in minutes from the `FirstHeartbeat` to the `LastHeartbeat`. It then performs another check to ensure that neither the time between `FirstHeartbeat` and `LastHeartbeat` or the length of the `UploadTimes` array is 0, returning `StatusInternalServerError` if either are 0. Otherwise, the handler calculates `averageUploadTime` and `averageUptime` using the following formulas:

- `averageUploadTime` = `UploadTimesSum / len(UploadTimes)`
- `averageUptime` = `(HearbeatCount / totalMinutes) * 100`

And returns the calculated values.

#### Time and Space complexity

Most functions and operations done within the server are done in `O(1)` time. The only exceptions are:

- `loadDeviceSet` is an `O(n)` function, with `n = number of device IDs in the CSV`. This runs only once at server startup.
- `append(device.UploadTimes, body.UploadTime)` is amortized `O(1)` operation. If a slice is not at capacity, an additional entry can be added in `O(1)` time. However, if the slice is at capacity, adding an entry would be `O(n)` time, where `n = size of slice`. However, thanks to Golang's internal `growslice()` function, whenever we increase the size of the slice beyond its capacity, Golang will automatically double the capacity, ensuring that future subsequent entries can be added in `O(1)` time. This will keep occuring until the slice has a capacity of 256 elements, after which the growth factor decreases to x1.25. So, while there will be cases where the time complexity of `append` is `O(n)`, those cases will become rarer as the capacity of the slice increases.

Thus, overall time complexity would be `O(n) + O(1) = O(n + 1) = O(n)`. 

For space, the only things kept in memory is the `devices` map. Within each value in the `devices` map, there is also the `UploadTimes` slice. The `devices` map would use `O(n)` space with `n = number of devices in devices.csv`, and each value within the map would use `O(m)` space, where `m = size of UploadTimes slice`. Thus, overall space complexity for this solution would `O(n*m)`


### Second Attempt

The second solution operates mostly the same as the previous solution, with a few key optimizations and changes:

- Models, Handlers, global variables, and logging middleware are separated into different packages: `models.go`, `handlers.go`, `store.go`, and `middleware.go` respectively. Additionally, `models.go`, `handlers.go`, and `store.go` are stored within a `internal` subdirectory, to make sure that they stay private to the server module. `middleware.go` is outside of this subdirectory as it is more reusable in different modules than the other `internal` packages.

- `DeviceMetrics` has been simplified to change `UploadTimes` to `UploadTimesCount`, moving from an integer array to just an integer.

`models.go` ontains only the structs for the request bodies, the responses, and `DeviceMetrics`. 

`handlers.go` contains all of the handler functions for the API endpoints, with the main difference that the global variables in the previous solution are now located within `store.go`, and `handlers.go` references that store.

`store.go` contains all the values previously handled as global variables. It also now handles initial creation of the `devices` map
and, most notably, read/write access to the `devices` map. The `Get` and `Update` functions now handle the `mut` mutex directly, and alleviates any concerns of possible deadlock from handling `mut` in the handler functions.

Beyond that separation of concerns, the solution operates identically to the previous solution, with the change to `DeviceMetrics` allowing for some extra performance.

#### Time and Space complexity

The main difference in time and space complexity come from the change in `DeviceMetrics`. Because the `UploadTimes` array has been changed to the `UploadTimesCount` integer, `append` is no longer called on `UploadTimes`. Instead, whenever an `HandleStatsPost` is called, `UploadTimesCount` is incremented by 1. With this change, `HandleStatsPost` is now a true `O(1)` time function since adding to an integer is faster than appending to a slice. Thus, overall time complexity of this solution is `O(n)`. This is a small gain in performance compared to the other solution.

The main performance gain is the space complexity. Since `UploadTimesCount` is an integer, each value within the `devices` map uses `O(1)` space as opposed to the `O(m)` space used in the previous solution due to `UploadTimes`. Thus, the overall space complexity is reduced from `O(m*n)` to just `O(n)`, where `n = number of devices within devices.csv`.

### Results

In both solutions, the expected return values for the statistics match the actual values produced from the server. The resulting `results.txt` file for each solution is stored within the corresponding directory for each solution. Solution 2 is the more space efficient of the two solutions, and slightly more time efficient.
