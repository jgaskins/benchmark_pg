require "pg"
require "benchmark"

pg = DB.open(ENV["DATABASE_URL"])

sql = <<-SQL
  select
    uuidv7() as id,
    'Test User' as name,
    now() as created_at
  from generate_series(1, 1000000) users
SQL
pp Benchmark.measure {
  pg.query_each sql do |rs|
    user = User.new(rs)
  end
}.total.seconds

struct User
  include DB::Serializable

  getter id : UUID
  getter name : String
  getter created_at : Time
end
