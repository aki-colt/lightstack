local root, page, limit = ...
local pagination = get(root, "pagination")
local data = get(root, "data")
local count = size(data)
local total = get(pagination, "total")
if not count or not total or total < 0 or total % 1 ~= 0 then return nil end
if get(pagination, "current_page") ~= page then return nil end

for i = 1, limit do
    if i > count then break end
    local work = get(data, i)
    if get(work, "is_public_domain") == true then
        emit(get(work, "title"), get(work, "artist_title"), "Art Institute of Chicago",
             get(work, "date_start"), get(work, "id"), get(work, "image_id"),
             get(work, "classification_titles"), get(work, "subject_titles"), work)
    end
end
return total > page * limit
