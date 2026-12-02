package nl

// goal describes what a bracket or expression is expected to be.
type goal int

const (
	goalAny goal = iota
	goalCmdBlock
	goalRepBlock
	goalList
	goalRepTask
	goalCmdTask
)

const (
	precMin    = -1
	precOr     = 4
	precEq     = 5
	precCmp    = 6
	precAdd    = 7
	precMul    = 8
	precPow    = 9
	precNormal = 10
	precOf     = 11
	precWith   = 13
)

// primSpec is the parser-facing signature of a primitive.
type primSpec struct {
	argc     int
	variadic bool
	optBlock bool
	prec     int
	goals    []goal // length argc; nil means all goalAny
	// ref0 means argument 0 is a variable name, not an expression (diffuse).
	ref0 bool
}

func (s primSpec) goalAt(i int) goal {
	if i >= 0 && i < len(s.goals) {
		return s.goals[i]
	}
	return goalAny
}

// infixSpec is a binary reporter. rightAssoc matters for ^ and of.
type infixSpec struct {
	prec      int
	right     bool
	repBlockR bool // right operand is a reporter block (with)
	repBlockL bool // left operand is a reporter block (of)
}

var infixOps = map[string]infixSpec{
	"or":        {precOr, false, false, false},
	"and":       {precOr, false, false, false},
	"xor":       {precOr, false, false, false},
	"=":         {precEq, false, false, false},
	"!=":        {precEq, false, false, false},
	"<":         {precCmp, false, false, false},
	">":         {precCmp, false, false, false},
	"<=":        {precCmp, false, false, false},
	">=":        {precCmp, false, false, false},
	"+":         {precAdd, false, false, false},
	"-":         {precAdd, false, false, false},
	"*":         {precMul, false, false, false},
	"/":         {precMul, false, false, false},
	"mod":       {precMul, false, false, false},
	"^":         {precPow, true, false, false},
	"of":        {precOf, true, false, true},
	"with":      {precWith, false, true, false},
	"with-min":  {precWith, false, true, false},
	"with-max":  {precWith, false, true, false},
	"in-radius": {precWith, false, false, false},
	"at-points": {precWith, false, false, false},
	"in-cone":   {precWith, false, false, false},
}

// infixTaskOp is an infix reporter that can be passed as a concise task,
// as in `reduce + xs` or `sort-by > xs`. `of` and `with` stay syntax.
func infixTaskOp(name string) bool {
	switch name {
	case "+", "-", "*", "/", "mod", "^", "=", "!=", "<", ">", "<=", ">=", "and", "or", "xor":
		return true
	default:
		return false
	}
}

// reporters with at least one argument, or variadic. Zero-arg reporters are
// resolved by name at runtime so that agent variables can share their names.
var reporters = map[string]primSpec{
	"turtle":                        {argc: 1, prec: precNormal},
	"patch":                         {argc: 2, prec: precNormal},
	"link":                          {argc: 2, prec: precNormal},
	"turtles-on":                    {argc: 1, prec: precNormal},
	"turtles-at":                    {argc: 2, prec: precNormal},
	"patch-ahead":                   {argc: 1, prec: precNormal},
	"patch-at":                      {argc: 2, prec: precNormal},
	"patch-left-and-ahead":          {argc: 2, prec: precNormal},
	"patch-right-and-ahead":         {argc: 2, prec: precNormal},
	"one-of":                        {argc: 1, prec: precNormal},
	"n-of":                          {argc: 2, prec: precNormal},
	"any?":                          {argc: 1, prec: precNormal},
	"all?":                          {argc: 2, prec: precNormal, goals: []goal{goalAny, goalRepBlock}},
	"count":                         {argc: 1, prec: precNormal},
	"sum":                           {argc: 1, prec: precNormal},
	"mean":                          {argc: 1, prec: precNormal},
	"max":                           {argc: 1, prec: precNormal},
	"min":                           {argc: 1, prec: precNormal},
	"variance":                      {argc: 1, prec: precNormal},
	"standard-deviation":            {argc: 1, prec: precNormal},
	"map":                           {argc: 2, variadic: true, prec: precNormal, goals: []goal{goalRepTask, goalAny}},
	"filter":                        {argc: 2, prec: precNormal, goals: []goal{goalRepTask, goalAny}},
	"reduce":                        {argc: 2, prec: precNormal, goals: []goal{goalRepTask, goalAny}},
	"n-values":                      {argc: 2, prec: precNormal, goals: []goal{goalAny, goalRepTask}},
	"range":                         {argc: 1, variadic: true, prec: precNormal},
	"random":                        {argc: 1, prec: precNormal},
	"random-float":                  {argc: 1, prec: precNormal},
	"scale-color":                   {argc: 4, prec: precNormal},
	"list":                          {argc: 2, variadic: true, prec: precNormal},
	"sentence":                      {argc: 2, variadic: true, prec: precNormal},
	"se":                            {argc: 2, variadic: true, prec: precNormal},
	"fput":                          {argc: 2, prec: precNormal},
	"lput":                          {argc: 2, prec: precNormal},
	"but-first":                     {argc: 1, prec: precNormal},
	"butfirst":                      {argc: 1, prec: precNormal},
	"bf":                            {argc: 1, prec: precNormal},
	"but-last":                      {argc: 1, prec: precNormal},
	"butlast":                       {argc: 1, prec: precNormal},
	"bl":                            {argc: 1, prec: precNormal},
	"first":                         {argc: 1, prec: precNormal},
	"last":                          {argc: 1, prec: precNormal},
	"item":                          {argc: 2, prec: precNormal},
	"length":                        {argc: 1, prec: precNormal},
	"empty?":                        {argc: 1, prec: precNormal},
	"member?":                       {argc: 2, prec: precNormal},
	"position":                      {argc: 2, prec: precNormal},
	"reverse":                       {argc: 1, prec: precNormal},
	"shuffle":                       {argc: 1, prec: precNormal},
	"sort":                          {argc: 1, prec: precNormal},
	"sort-by":                       {argc: 2, prec: precNormal, goals: []goal{goalRepTask, goalAny}},
	"sort-on":                       {argc: 2, prec: precNormal, goals: []goal{goalRepBlock, goalAny}},
	"remove":                        {argc: 2, prec: precNormal},
	"remove-item":                   {argc: 2, prec: precNormal},
	"remove-duplicates":             {argc: 1, prec: precNormal},
	"replace-item":                  {argc: 3, prec: precNormal},
	"sublist":                       {argc: 3, prec: precNormal},
	"word":                          {argc: 2, variadic: true, prec: precNormal},
	"substring":                     {argc: 3, prec: precNormal},
	"read-from-string":              {argc: 1, prec: precNormal},
	"not":                           {argc: 1, prec: precNormal},
	"abs":                           {argc: 1, prec: precNormal},
	"round":                         {argc: 1, prec: precNormal},
	"floor":                         {argc: 1, prec: precNormal},
	"ceiling":                       {argc: 1, prec: precNormal},
	"precision":                     {argc: 2, prec: precNormal},
	"int":                           {argc: 1, prec: precNormal},
	"sqrt":                          {argc: 1, prec: precNormal},
	"random-normal":                 {argc: 2, prec: precNormal},
	"random-exponential":            {argc: 1, prec: precNormal},
	"modes":                         {argc: 1, prec: precNormal},
	"median":                        {argc: 1, prec: precNormal},
	"sin":                           {argc: 1, prec: precNormal},
	"cos":                           {argc: 1, prec: precNormal},
	"tan":                           {argc: 1, prec: precNormal},
	"asin":                          {argc: 1, prec: precNormal},
	"acos":                          {argc: 1, prec: precNormal},
	"atan":                          {argc: 2, prec: precNormal},
	"ln":                            {argc: 1, prec: precNormal},
	"log":                           {argc: 2, prec: precNormal},
	"exp":                           {argc: 1, prec: precNormal},
	"remainder":                     {argc: 2, prec: precNormal},
	"subtract-headings":             {argc: 2, prec: precNormal},
	"other":                         {argc: 1, prec: precNormal},
	"distance":                      {argc: 1, prec: precNormal},
	"distancexy":                    {argc: 2, prec: precNormal},
	"towards":                       {argc: 1, prec: precNormal},
	"towardsxy":                     {argc: 2, prec: precNormal},
	"can-move?":                     {argc: 1, prec: precNormal},
	"shade-of?":                     {argc: 2, prec: precNormal},
	"patch-at-heading-and-distance": {argc: 2, prec: precNormal},
	"random-poisson":                {argc: 1, prec: precNormal},
	"up-to-n-of":                    {argc: 2, prec: precNormal},
	"insert-item":                   {argc: 3, prec: precNormal},
	"plot-pen-exists?":              {argc: 1, prec: precNormal},
	"file-exists?":                  {argc: 1, prec: precNormal},
	"file-at-end?":                  {argc: 0},
	"file-read":                     {argc: 0},
	"file-read-line":                {argc: 0},
	"file-read-characters":          {argc: 1, prec: precNormal},
	"user-file":                     {argc: 0},
	"user-new-file":                 {argc: 0},
	"user-directory":                {argc: 0},
	"ifelse-value":                  {argc: 3, variadic: true, prec: 3, goals: []goal{goalAny, goalRepBlock, goalRepBlock}},
	"is-number?":                    {argc: 1, prec: precNormal},
	"is-string?":                    {argc: 1, prec: precNormal},
	"is-list?":                      {argc: 1, prec: precNormal},
	"is-boolean?":                   {argc: 1, prec: precNormal},
	"is-agent?":                     {argc: 1, prec: precNormal},
	"is-turtle?":                    {argc: 1, prec: precNormal},
	"is-patch?":                     {argc: 1, prec: precNormal},
	"is-link?":                      {argc: 1, prec: precNormal},
	"is-nobody?":                    {argc: 1, prec: precNormal},
	"is-agentset?":                  {argc: 1, prec: precNormal},
	"is-turtle-set?":                {argc: 1, prec: precNormal},
	"is-patch-set?":                 {argc: 1, prec: precNormal},
	"is-link-set?":                  {argc: 1, prec: precNormal},
	"max-one-of":                    {argc: 2, prec: precNormal, goals: []goal{goalAny, goalRepBlock}},
	"min-one-of":                    {argc: 2, prec: precNormal, goals: []goal{goalAny, goalRepBlock}},
	"max-n-of":                      {argc: 3, prec: precNormal, goals: []goal{goalAny, goalAny, goalRepBlock}},
	"min-n-of":                      {argc: 3, prec: precNormal, goals: []goal{goalAny, goalAny, goalRepBlock}},
	"runresult":                     {argc: 1, variadic: true, prec: precNormal},
	"run-result":                    {argc: 1, variadic: true, prec: precNormal},
	"turtle-set":                    {argc: 1, variadic: true, prec: precNormal},
	"patch-set":                     {argc: 1, variadic: true, prec: precNormal},
	"link-set":                      {argc: 1, variadic: true, prec: precNormal},
	"in-link-from":                  {argc: 1, prec: precNormal},
	"out-link-to":                   {argc: 1, prec: precNormal},
	"link-with":                     {argc: 1, prec: precNormal},
	"link-neighbor?":                {argc: 1, prec: precNormal},
	"in-link-neighbor?":             {argc: 1, prec: precNormal},
	"out-link-neighbor?":            {argc: 1, prec: precNormal},
	"approximate":                   {argc: 2, prec: precNormal},
	"rgb":                           {argc: 3, prec: precNormal},
	"hsb":                           {argc: 3, prec: precNormal},
	"extract-rgb":                   {argc: 1, prec: precNormal},
	"extract-hsb":                   {argc: 1, prec: precNormal},
	"approximate-rgb":               {argc: 3, prec: precNormal},
	"approximate-hsb":               {argc: 3, prec: precNormal},
	"user-input":                    {argc: 1, prec: precNormal},
	"user-yes-or-no?":               {argc: 1, prec: precNormal},
	"user-one-of":                   {argc: 2, prec: precNormal},
}

// zeroArgReporters are names that evaluate as reporters when they are not
// variables. Color constants are included.
var zeroArgReporters = map[string]bool{
	"turtles": true, "patches": true, "links": true,
	"turtles-here": true, "patch-here": true,
	"dx": true, "dy": true,
	"neighbors": true, "neighbors4": true,
	"myself": true, "self": true, "other": false,
	"min-pxcor": true, "max-pxcor": true, "min-pycor": true, "max-pycor": true,
	"world-width": true, "world-height": true, "patch-size": true,
	"ticks": true, "timer": true, "new-seed": true,
	"random-xcor": true, "random-ycor": true, "random-pxcor": true, "random-pycor": true,
	"true": true, "false": true, "nobody": true,
	"netlogo-web?":            true,
	"pi":                      true,
	"base-colors":             true,
	"error-message":           true,
	"hubnet-message-waiting?": true,
	"hubnet-enter-message?":   true,
	"hubnet-exit-message?":    true,
	"hubnet-message":          true,
	"hubnet-message-source":   true,
	"hubnet-message-tag":      true,
	"hubnet-clients-list":     true,
	"mouse-down?":             true, "mouse-inside?": true,
	"mouse-xcor": true, "mouse-ycor": true,
	"file-at-end?": true, "file-read": true, "file-read-line": true,
	"user-file": true, "user-new-file": true, "user-directory": true,
	"both-ends": true, "link-neighbors": true, "my-links": true,
	"my-in-links": true, "my-out-links": true,
	"in-link-neighbors": true, "out-link-neighbors": true,
	"subject":    true,
	"shapes":     true,
	"no-turtles": true, "no-patches": true, "no-links": true,
	"link-heading":             true,
	"e":                        true,
	"behaviorspace-run-number": true,
}

func init() {
	for name := range colorNames {
		zeroArgReporters[name] = true
	}
}

var commands = map[string]primSpec{
	"clear-all": {argc: 0}, "ca": {argc: 0},
	"set-chooser-items": {argc: 2},
	"on-chooser":        {argc: 2},
	"clear-turtles":     {argc: 0}, "ct": {argc: 0},
	"clear-patches": {argc: 0}, "cp": {argc: 0},
	"clear-globals":                 {argc: 0},
	"clear-links":                   {argc: 0},
	"clear-ticks":                   {argc: 0},
	"error":                         {argc: 1},
	"hide-link":                     {argc: 0},
	"show-link":                     {argc: 0},
	"histogram":                     {argc: 1},
	"set-histogram-num-bars":        {argc: 1},
	"set-plot-pen-color":            {argc: 1},
	"set-plot-pen-mode":             {argc: 1},
	"set-plot-pen-interval":         {argc: 1},
	"hubnet-reset":                  {argc: 0},
	"hubnet-fetch-message":          {argc: 0},
	"hubnet-broadcast":              {argc: 2},
	"hubnet-broadcast-message":      {argc: 1},
	"hubnet-send":                   {argc: 3},
	"hubnet-send-follow":            {argc: 3, variadic: true},
	"hubnet-send-watch":             {argc: 2},
	"hubnet-send-override":          {argc: 4, goals: []goal{goalAny, goalAny, goalAny, goalRepBlock}},
	"hubnet-clear-override":         {argc: 3},
	"hubnet-clear-overrides":        {argc: 1},
	"hubnet-reset-perspective":      {argc: 1},
	"hubnet-kick-client":            {argc: 1},
	"hubnet-kick-all-clients":       {argc: 0},
	"hubnet-make-plot-narrowcast":   {argc: 1},
	"__hubnet-make-plot-narrowcast": {argc: 1},
	"hubnet-clear-plot":             {argc: 1},
	"__hubnet-clear-plot":           {argc: 1},
	"hubnet-plot":                   {argc: 2},
	"__hubnet-plot":                 {argc: 2},
	"hubnet-create-client":          {argc: 0},
	"__hubnet-create-client":        {argc: 0},
	"inspect":                       {argc: 1},
	"stop-inspecting":               {argc: 1},
	"stop-inspecting-dead-agents":   {argc: 0},
	"export-interface":              {argc: 1},
	"__set-line-thickness":          {argc: 1},
	"clear-drawing":                 {argc: 0}, "cd": {argc: 0},
	"clear-output":    {argc: 0},
	"clear-all-plots": {argc: 0},
	"clear-plot":      {argc: 0},
	"setup-plots":     {argc: 0},
	"update-plots":    {argc: 0},
	"reset-ticks":     {argc: 0},
	"tick":            {argc: 0},
	"tick-advance":    {argc: 1},
	"random-seed":     {argc: 1},
	"die":             {argc: 0},
	"fd":              {argc: 1}, "forward": {argc: 1},
	"bk": {argc: 1}, "back": {argc: 1},
	"jump": {argc: 1},
	"rt":   {argc: 1}, "right": {argc: 1},
	"lt": {argc: 1}, "left": {argc: 1},
	"setxy":    {argc: 2},
	"move-to":  {argc: 1},
	"facexy":   {argc: 2},
	"face":     {argc: 1},
	"home":     {argc: 0},
	"pen-down": {argc: 0}, "pd": {argc: 0}, "pendown": {argc: 0},
	"pen-up": {argc: 0}, "pu": {argc: 0}, "penup": {argc: 0},
	"pen-erase": {argc: 0}, "pe": {argc: 0},
	"stamp":       {argc: 0},
	"stamp-erase": {argc: 0},
	"hide-turtle": {argc: 0}, "ht": {argc: 0},
	"show-turtle": {argc: 0}, "st": {argc: 0},
	"print":                     {argc: 1},
	"show":                      {argc: 1},
	"type":                      {argc: 1},
	"write":                     {argc: 1},
	"output-print":              {argc: 1},
	"output-show":               {argc: 1},
	"output-type":               {argc: 1},
	"output-write":              {argc: 1},
	"user-message":              {argc: 1},
	"resize-world":              {argc: 4},
	"set-default-shape":         {argc: 2},
	"set-patch-size":            {argc: 1},
	"diffuse":                   {argc: 2, ref0: true},
	"diffuse4":                  {argc: 2, ref0: true},
	"uphill":                    {argc: 1, ref0: true},
	"uphill4":                   {argc: 1, ref0: true},
	"downhill":                  {argc: 1, ref0: true},
	"downhill4":                 {argc: 1, ref0: true},
	"beep":                      {argc: 0},
	"reset-timer":               {argc: 0},
	"wait":                      {argc: 1},
	"display":                   {argc: 0},
	"no-display":                {argc: 0},
	"run":                       {argc: 1, variadic: true, goals: []goal{goalCmdTask}},
	"create-link-with":          {argc: 1, optBlock: true},
	"create-links-with":         {argc: 1, optBlock: true},
	"create-link-to":            {argc: 1, optBlock: true},
	"create-links-to":           {argc: 1, optBlock: true},
	"create-link-from":          {argc: 1, optBlock: true},
	"create-links-from":         {argc: 1, optBlock: true},
	"layout-circle":             {argc: 2},
	"plot":                      {argc: 1},
	"plotxy":                    {argc: 2},
	"plot-pen-up":               {argc: 0},
	"plot-pen-down":             {argc: 0},
	"plot-pen-reset":            {argc: 0},
	"tie":                       {argc: 0},
	"untie":                     {argc: 0},
	"layout-spring":             {argc: 5},
	"file-open":                 {argc: 1},
	"file-close":                {argc: 0},
	"file-close-all":            {argc: 0},
	"file-delete":               {argc: 1},
	"file-flush":                {argc: 0},
	"import-world":              {argc: 1},
	"export-world":              {argc: 1},
	"import-pcolors":            {argc: 1},
	"import-pcolors-rgb":        {argc: 1},
	"import-drawing":            {argc: 1},
	"file-print":                {argc: 1},
	"file-type":                 {argc: 1},
	"file-show":                 {argc: 1},
	"file-write":                {argc: 1},
	"set-plot-x-range":          {argc: 2},
	"set-plot-y-range":          {argc: 2},
	"set-current-plot":          {argc: 1},
	"set-current-plot-pen":      {argc: 1},
	"auto-plot-on":              {argc: 0},
	"autoplot-on":               {argc: 0},
	"auto-plot-off":             {argc: 0},
	"autoplot-off":              {argc: 0},
	"create-temporary-plot-pen": {argc: 1},
	"watch":                     {argc: 1},
	"follow":                    {argc: 1},
	"ride":                      {argc: 1},
	"reset-perspective":         {argc: 0},
	"rp":                        {argc: 0},
	"watch-me":                  {argc: 0},
	"follow-me":                 {argc: 0},
	"ride-me":                   {argc: 0},
}

// constantReporters can appear inside literal lists.
var constantReporters = map[string]bool{
	"true": true, "false": true, "nobody": true,
}

func init() {
	for name := range colorNames {
		constantReporters[name] = true
	}
}
