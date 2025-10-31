# awk '{
#     total = 0
#     for (i = 1; i < 4; i++) {
#         total += $i
#         print i, $i, total
#     }
#     mean = total / 3
#     print "Mean value:", mean
# }' tempfile


# # awk '{
# # total = 0
# # for (var = 1; var < 4; var++)
# # {
# # total += $var
# # }
# # mean = total / 3
# # print "Mean value:",mean
# # }' tempfile

# awk '
function green(s) {
    printf "\033[1;32m" s "\033[0m\n"
}

BEGIN {
    FS = ":"
    green(" name: UID:, CMD")
    # printf "%10s %5s %17s\n", $1,
}
{
    printf "%10s %5d %17s\n", $1, $3, $7
}
# ' /etc/passwd