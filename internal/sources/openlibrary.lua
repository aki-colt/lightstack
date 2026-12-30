local root, page, limit = ...
local docs = get(root, "docs")
local total = get(root, "numFound") or get(root, "num_found")
local count = size(docs)
if not count or not total or total < 0 or total % 1 ~= 0 then return nil end

for i = 1, limit do
    if i > count then break end
    local book = get(docs, i)
    local names = get(book, "author_name")
    local author = ""
    for n = 1, 3 do
        local name = get(names, n)
        if not name then break end
        if author ~= "" then author = author .. ", " end
        author = author .. name
    end
    emit(get(book, "title"), author, get(get(book, "publisher"), 1),
         get(book, "first_publish_year"), get(book, "key"), nil, get(book, "subject"), nil, book)
end
return total > page * limit
