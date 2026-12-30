local root, page, limit = ...
if get(root, "status") ~= "ok" then return nil end
local message = get(root, "message")
local items = get(message, "items")
local count = size(items)
local total = get(message, "total-results")
if not count or not total or total < 0 or total % 1 ~= 0 then return nil end

for i = 1, limit do
    if i > count then break end
    local work = get(items, i)
    local names = get(work, "author")
    local author = ""
    for n = 1, 3 do
        local person = get(names, n)
        if not person then break end
        local name = get(person, "name")
        if not name then
            local given = get(person, "given") or ""
            local family = get(person, "family") or ""
            if given ~= "" and family ~= "" then
                name = given .. " " .. family
            else
                name = given .. family
            end
        end
        if name ~= "" then
            if author ~= "" then author = author .. ", " end
            author = author .. name
        end
    end
    local dates = get(get(work, "published"), "date-parts")
    emit(get(get(work, "title"), 1), author, get(work, "publisher"),
         get(get(dates, 1), 1), get(work, "DOI"), nil, get(work, "subject"), nil, work)
end
return total > page * limit
