function dump(tbl)
    function d(tbl)
        io.write("{")
        for k, v in pairs(tbl) do
            io.write(k .. " = ")
            if type(v) == "table" then
                d(v)
            else
                io.write(tostring(v))
            end
            io.write(", ")
        end
        io.write("}")
    end
    d(tbl)
    io.write("\n")
end

local core = caravel.core

local d = core.debug("this will be in the file!")

if d.error == nil then
  print("output: " .. d.output)
else
  print("error: " .. d.error)
end

local f = caravel.core.file({
  path = "/tmp/success.txt",
  content = d.output,
})
if f.error ~= nil then
  print("error:" .. f.error)
else
  if f.changed then
    print("wrote file to path <f.module.created>: " .. f.module.created)
  else
    print("file already exists")
  end

end
