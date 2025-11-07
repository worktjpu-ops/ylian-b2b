package redis_queue

// luaSize Get the Lua script for computing the size of queue.
//
// KEYS[1] - The name of the primary queue
// KEYS[2] - The name of the "delayed" queue
// KEYS[3] - The name of the "reserved" queue
const luaSize = `
return redis.call('llen', KEYS[1]) + redis.call('zcard', KEYS[2]) + redis.call('zcard', KEYS[3])
`

// luaPush Get the Lua script for pushing jobs onto the queue.
//
// KEYS[1] - The queue to push the job onto, for example: queues:foo
// KEYS[2] - The notification list fot the queue we are pushing jobs onto, for example: queues:foo:notify
// ARGV[1] - The job payload
const luaPush = `
-- Push the job onto the queue...
redis.call('rpush', KEYS[1], ARGV[1])
-- Push a notification onto the "notify" queue...
redis.call('rpush', KEYS[2], 1)
`

// luaPop Get the Lua script for popping the next job off of the queue.
//
// KEYS[1] - The queue to pop jobs from, for example: queues:foo
// KEYS[2] - The queue meta, for example: queues:foo:meta
// KEYS[3] - The queue to place reserved jobs on, for example: queues:foo:reserved
// KEYS[4] - The notify queue
// ARGV[1] - The time at which the reserved job will expire
const luaPop = `
-- Pop the first job off of the queue...
local key = redis.call('lpop', KEYS[1])
local reserved = false
if not key then
    return ""
end
local job = redis.call('hget', KEYS[2], key)
if job then
	reserved = cjson.decode(job)
	reserved['attempts'] = reserved['attempts'] + 1
	reserved = cjson.encode(reserved)
	redis.call('hset', KEYS[2], key, reserved)
    redis.call('zadd', KEYS[3], ARGV[1], key)
	redis.call('lpop', KEYS[4])
end

return job
`

// luaDelete Get the Lua script for delete reserved jobs.
//
// KEYS[1] - The "meta" queue we release jobs onto, for example: queues:foo:meta
// KEYS[2] - The queue the jobs are currently on, for example: queues:foo:reserved
// ARGV[1] - The raw payload of the job to add to the "delayed" queue
const luaDelete = `
-- Remove the job from the current queue...
redis.call('zrem', KEYS[2], ARGV[1])

-- Remove the job from the current queue meta ...
redis.call('hdel', KEYS[1], ARGV[1])

return true
`

// luaRelease Get the Lua script for releasing reserved jobs.
//
// KEYS[1] - The "delayed" queue we release jobs onto, for example: queues:foo:delayed
// KEYS[2] - The queue the jobs are currently on, for example: queues:foo:reserved
// ARGV[1] - The raw payload of the job to add to the "delayed" queue
// ARGV[2] - The UNIX timestamp at which the job should become available
const luaRelease = `
-- Remove the job from the current queue...
redis.call('zrem', KEYS[2], ARGV[1])

-- Add the job onto the "delayed" queue...
redis.call('zadd', KEYS[1], ARGV[2], ARGV[1])

return true
`

// luaMigrateExpiredJobs Get the Lua script to migrate expired jobs back onto the queue.
//
// KEYS[1] - The queue we are removing jobs from, for example: queues:foo:reserved
// KEYS[2] - The queue we are moving jobs to, for example: queues:foo
// KEYS[3] - The notification list for the queue we are moving jobs to, for example queues:foo:notify
// ARGV[1] - The current UNIX timestamp
const luaMigrateExpiredJobs = `
-- Get all of the jobs with an expired "score"...
local val = redis.call('zrangebyscore', KEYS[1], '-inf', ARGV[1])

-- If we have values in the array, we will remove them from the first queue
-- and add them onto the destination queue in chunks of 100, which moves
-- all of the appropriate jobs onto the destination queue very safely.
if(next(val) ~= nil) then
    redis.call('zremrangebyrank', KEYS[1], 0, #val - 1)

    for i = 1, #val, 100 do
        redis.call('rpush', KEYS[2], unpack(val, i, math.min(i+99, #val)))
        -- Push a notification for every job that was migrated...
        for j = i, math.min(i+99, #val) do
            redis.call('rpush', KEYS[3], 1)
        end
    end
end

return val
`

// luaClear Get the Lua script for removing all jobs from the queue.
//
// KEYS[1] - The name of the primary queue
// KEYS[2] - The name of the "meta" queue
// KEYS[3] - The name of the "delayed" queue
// KEYS[4] - The name of the "reserved" queue
const luaClear = `
local size = redis.call('llen', KEYS[1]) + redis.call('zcard', KEYS[2]) + redis.call('zcard', KEYS[3])
redis.call('del', KEYS[1], KEYS[2], KEYS[3])
return size
`
