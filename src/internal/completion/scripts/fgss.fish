# fgss fish completion: fgss completion fish | source
# (or save as ~/.config/fish/completions/fgss.fish)
function __fgss_args --description 'non-option words after fgss, before the cursor'
    set -l words (commandline -opc)
    set -e words[1]
    for w in $words
        string match -q -- '-*' $w; or echo $w
    end
end

function __fgss_at --description 'true if the first word is $argv[1] and the cursor is at word $argv[2] after it'
    set -l a (__fgss_args)
    test (count $a) -eq $argv[2]; and test "$a[1]" = $argv[1]
end

function __fgss_hosts --description 'hosts for the last segment of a comma list'
    set -l tok (commandline -ct)
    set -l head (string replace -r '[^,]*$' '' -- $tok)
    set -l tail (string replace -r '^.*,' '' -- $tok)
    for line in (fgss hosts --desc -- $tail 2>/dev/null)
        echo $head$line
    end
    if string match -q -- '@*' $tail
        for g in (fgss groups --names 2>/dev/null)
            string match -q -- "$tail*" $g; and echo $head$g
        end
    end
end

complete -c fgss -f
complete -c fgss -n 'test (count (__fgss_args)) -eq 0' -a 'run hosts groups generate add remove plugins config version help completion'
complete -c fgss -s h -l help -d 'show help'
complete -c fgss -l version -d 'print the version'
complete -c fgss -l verbose -d 'verbose output'
complete -c fgss -n '__fgss_at run 1' -a '(__fgss_hosts)'
complete -c fgss -n '__fgss_at run 2; and not string match -q "*/*" -- (commandline -ct)' -a '(fgss plugins --desc -- (commandline -ct) 2>/dev/null)'
# Typing a path (./x, scripts/x) switches to ordinary file completion.
complete -c fgss -n '__fgss_at run 2; and string match -q "*/*" -- (commandline -ct)' -F
complete -c fgss -n '__fgss_at completion 1' -a 'bash zsh fish'
complete -c fgss -n '__fgss_at config 1' -l example -d 'print the documented example config'
for o in address port user key jump group
    complete -c fgss -n '__fgss_at add 1' -l $o -r
end
complete -c fgss -n '__fgss_at remove 1' -a '(fgss hosts --names 2>/dev/null)'
