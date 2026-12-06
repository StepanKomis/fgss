# fgss bash completion: eval "$(fgss completion bash)"
_fgss() {
    local cur=${COMP_WORDS[COMP_CWORD]} i w cmd= pos=0
    for ((i = 1; i < COMP_CWORD; i++)); do
        w=${COMP_WORDS[i]}
        [[ $w == -* ]] && continue
        if [[ -z $cmd ]]; then cmd=$w; else ((pos++)); fi
    done

    if [[ -z $cmd ]]; then
        if [[ $cur == -* ]]; then
            COMPREPLY=($(compgen -W "-h --help --version --verbose" -- "$cur"))
        else
            COMPREPLY=($(compgen -W "run hosts groups generate add remove plugins config version help completion" -- "$cur"))
        fi
        return
    fi

    case $cmd in
    run)
        if ((pos == 0)); then
            # Substring matches, so no prefix filtering here. Hosts are a
            # comma list: search the last segment, keep the earlier ones.
            local head=${cur%"${cur##*,}"} tail=${cur##*,} h
            local IFS=$'\n'
            COMPREPLY=()
            for h in $(fgss groups --names 2>/dev/null) $(fgss hosts --names -- "$tail" 2>/dev/null); do
                [[ $h == @* && $h != "$tail"* ]] && continue
                COMPREPLY+=("$head$h")
            done
        elif ((pos == 1)); then
            # <script>: installed plugins and runnable files in ".";
            # a typed path falls back to ordinary file completion.
            if [[ $cur == */* ]]; then
                compopt -o default 2>/dev/null
                COMPREPLY=()
            else
                local IFS=$'\n'
                COMPREPLY=($(fgss plugins -- "$cur" 2>/dev/null))
            fi
        else
            compopt -o default 2>/dev/null
            COMPREPLY=()
        fi
        ;;
    hosts | groups | generate)
        COMPREPLY=()
        ;;
    add)
        local IFS=$'\n'
        COMPREPLY=($(fgss hosts --ssh --names -- "$cur" 2>/dev/null))
        ;;
    remove)
        COMPREPLY=($(compgen -W "$(fgss hosts --names 2>/dev/null)" -- "$cur"))
        ;;
    config)
        COMPREPLY=($(compgen -W "--example" -- "$cur"))
        ;;
    completion)
        ((pos == 0)) && COMPREPLY=($(compgen -W "bash zsh fish" -- "$cur"))
        ;;
    esac
}
complete -F _fgss fgss
