(
    export GOROOT="$work/probe"
    cp membership_test.go "$GOROOT/src/regexp/syntax/"
    cp terminal_guard_linux_test.go pair_guard_linux_test.go block_guard_test.go oracle_test.go exhaustive_test.go "$GOROOT/src/regexp/"
    "$GOROOT/bin/go" test -count=1 regexp/... go/build
    "$GOROOT/bin/go" vet regexp/...
    "$GOROOT/bin/go" test -count=1 -v -run '^Test(InfixRepeat|InfixDisjoint|SharedInfix|BoundedRun|BoundedRunBlocks|LiteralWordEnds|LiteralWordGuard|IteratorLongest|BacktrackCaptureReuse|BacktrackWinner|WordDomain|WholeWordBytes|WordMinimum|LiteralSparseProbe|InitialRunByte|GapOpposite|SuffixPrefix|SingleByteParse|BacktrackPrefix|ExactEnd|ListClassSamples|ListClassBounds|ListClassChoices|UTF8List|TailStart|OptionalChain|LiteralLeadOrder|InteriorTails|ProgramEstimate|SparsePivot|ClassTails|CommonRun|UnsharedRun|RunTransitions|SparseSamples|RunOffsets|DirectRepeat|NestedUnaryCompile|AssertionPairs|RenderedRunes|FoldBudget|WordMembership|LiteralSizeGuard|LiteralRun|IgnoredCaptureRune|RepeatInputBound|LiteralLead|LiteralByte|LiteralClusters|ByteRun|RunMembership)' regexp/...
    "$GOROOT/bin/go" test -race -count=1 regexp/...
    GOEXPERIMENT=nosimdstable "$GOROOT/bin/go" test -count=1 regexp/...
    "$GOROOT/bin/go" test -count=1 -gcflags=all=-d=checkptr=2 -run '^Test(Infix|SharedInfix|BoundedRun|Iterator|Class|Literal|FactoredPrefix|StartBlocks|StartGuard|VectorLaneOrder|EmptyBlocks|PrefixRange|PrefixClassFilter|PrefixClassPairs|GapWindow|GapRetry)' regexp
    cp winner_fuzz_test.go lead_fuzz_test.go iterator_fuzz_test.go native_fuzz_test.go branch_fuzz_test.go range_fuzz_test.go list_fuzz_test.go pair_class_fuzz_test.go gap_fuzz_test.go "$GOROOT/src/regexp/"
    for name in FuzzIteratorLongest FuzzClassLeads FuzzIteratorState FuzzLiteralDensity FuzzLiteralClusters FuzzFactoredPrefix FuzzPrefixRange FuzzOrderedList FuzzFoldedList FuzzLiteralList FuzzPrefixPairs FuzzGapWindow; do
        echo "Testing $name"
        (cd "$GOROOT/src/regexp" && "$GOROOT/bin/go" test -parallel=2 -count=1 -run '^$' -fuzz "^$name$" -fuzztime=8s .)
    done
    cp branches_test.go "$GOROOT/src/regexp/supplemental_branches_test.go"
    "$GOROOT/bin/go" test -count=1 -run '^Test(FoldedStarts|CompileCaptures|QuoteMetaBytes|BacktrackRange|QueueReset|QueueLookahead|QueueRune|BacktrackGreedyDot|ClassOverlap|LiteralNearMiss|ExactEnd|IteratorState|IteratorIsolation|IteratorBoundary|IteratorCallbacks|IteratorDeferredEnd|ClassLeads|ClassGaps|VectorStarts|OnePassExecution|OnePassReadAhead|LiteralWidth|GapSearch|GapFallback|GapMarkers|GapPriority|GapCredit|WordSet|WholeWord|LineSearch|LeadingRuns|LeadingRunLimit|LiteralProbeShift|IteratorPadding|GroupSearch|GroupStarts|GroupFallback|BranchEquivalence|StartNibbleCollisions|ClassRunChoices|InfixClass|LiteralBlockEdges|LiteralTransition|LiteralPair|LiteralFilter|LiteralFilterLimits|LiteralRoute|LiteralGuard|FactoredPrefix|StartBlocks|StartGuard|VectorLaneOrder|EmptyBlocks|PrefixRange|PrefixClassFilter|PrefixClassPairs|GapBounds|GapWindow|GapRetry)$' -v regexp
)
bash build.sh
fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
for side in stock trial probe; do
    export GOROOT="$work/$side"
    "$GOROOT/bin/go" test -c -o "$work/$side.cost" gap_test.go
    "$GOROOT/bin/go" build -o "$work/$side.cross" cross.go
    "$work/$side.cross" patterns.txt extra.txt gaps.txt > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
    "$GOROOT/bin/go" build -o "$work/$side.once" once.go
    "$work/$side.once" > "$out/$side.once"
    cmp "$out/stock.once" "$out/$side.once"
done
export GOMAXPROCS=1 CORPUS="$doc/input-text.txt" BOOK="$work/rebar/benchmarks/haystacks/sherlock.txt"
python3 measure.py
mkdir -p "$out/leading"
python3 leading.py "$work" "$PWD" "$out/leading"
for sequence in "stock trial probe" "probe trial stock" "trial probe stock" "stock probe trial" "probe stock trial" "trial stock probe"; do
    for side in $sequence; do
        "$work/$side.cost" -test.run='^$' -test.bench=. -test.benchtime=60ms -test.benchmem >>"$out/$side.cost"
    done
done
for suite in corpus rsc extra leipzig followup source edges gaps; do
    mkdir "$out/$suite"
    python3 "$suite.py" "$work" "$work/rebar" "$out/$suite"
done
