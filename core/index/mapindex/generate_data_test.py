from random import randint

path_max_depth = 3

dir_names = [
    "abc",
    "test",
    "folder",
    "directory",
]

file_names = [
    "",
    "abc",
    "file",
    "entry",
    "report",
]

extensions = [
    "",
    "txt",
    "csv",
    "bin",
    "exe",
    "pdf",
    "zip",
    "xlsx",
]


def generate_paths(depth: int) -> list:
    global dir_names
    if depth <= 0:
        return [""]
    parent_dirs = generate_paths(depth - 1)
    return [
        parent_dir + "/" + current_dir
        for parent_dir in parent_dirs
        for current_dir in dir_names
    ]


for depth in range(path_max_depth + 1):
    for current_path in generate_paths(depth):
        for current_file in file_names:
            for current_ext in extensions:
                print(
                    '\t"%s%s": mapindex.MapIndexEntry{%d, %d},'
                    % (
                        (
                            current_path + "/" + current_file
                            if len(current_path) > 0
                            else current_file
                        ),
                        ("." + current_ext if len(current_ext) > 0 else ""),
                        randint(64, 1073741824),
                        randint(64, 1073741824),
                    )
                )
