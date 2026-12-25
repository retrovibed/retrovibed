import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'field.dart';
import 'queryer.controller.dart';
import 'suggestion.list.dart';
import 'parser.results.dart';
import 'parser.states.dart';
import 'queryer.filter.dart';
import 'queryer.mode.dart';

class Queryer extends StatefulWidget {
  static const EdgeInsets kPadding = const EdgeInsets.symmetric(horizontal: ds.Defaults.kPaddingDouble / 2);
  static const Widget zerobox = SizedBox();
  static const kInput = InputDecoration(
    hintText: 'Search… (@ for filters)',
    isDense: true,
    contentPadding: const EdgeInsets.symmetric(
      horizontal: 8,
      vertical: 12,
    ),
    border: InputBorder.none,
    enabledBorder: InputBorder.none,
    focusedBorder: UnderlineInputBorder(
      borderSide: BorderSide(color: ds.Defaults.kHighlight),
    ),
  );

  final void Function(String) onQuery;
  final List<Field> fields;
  final InputDecoration input;
  final bool autofocus;
  final bool disabled;
  final EdgeInsets padding;
  // drawn around the search row, the filter chips sit below it, outside of it.
  final Decoration decoration;
  final TextEditingController? controller;
  final FocusNode? focusNode;
  final List<Widget> leading;
  final List<Widget> trailing;
  final Widget help;
  // the most suggestions shown in the dropdown.
  final int maxSuggestions;

  const Queryer(
    this.onQuery,
    this.fields, {
    super.key,
    this.input = kInput,
    this.padding = Queryer.kPadding,
    this.decoration = const BoxDecoration(),
    this.autofocus = false,
    this.disabled = false,
    this.controller,
    this.focusNode,
    this.leading = const [],
    this.trailing = const [],
    this.help = ds.HelpScope.None,
    this.maxSuggestions = 8,
  });

  @override
  State<Queryer> createState() => _QueryerState();
}

class _QueryerState extends State<Queryer> {
  late TextEditingController _ctrl;
  final GlobalKey<SuggestionListState> _suggestionKey = GlobalKey();
  ParserResult _mode = ParserResult.close;
  final FocusNode _modeFocusNode = FocusNode();
  // Marker wrapping the search TextField (canRequestFocus:false so it never
  // becomes the focused node itself) — .hasFocus reports true whenever the
  // TextField or a descendant of it holds focus. Used to scope arrow-key
  // suggestion-cycling to only when the user is actually typing in the
  // search box, not when focus has moved into an open field editor (e.g. a
  // calendar), where arrows should drive normal focus navigation instead.
  final FocusNode _searchFieldMarker = FocusNode(canRequestFocus: false, skipTraversal: true);
  List<ParserResult> _filters = [];
  Widget? _updating;
  bool _editing = false;
  Parser _parser = Parser([], (ctx, range, content, {completed}) {}, GlobalKey());

  void _resetParser() => _parser = Parser(widget.fields, _replace, _suggestionKey, limit: widget.maxSuggestions);

  @override
  void initState() {
    super.initState();
    _ctrl = widget.controller ?? QueryController();
    _ctrl.addListener(_onText);
    _resetParser();
    _hints();
  }

  @override
  void didUpdateWidget(Queryer oldWidget) {
    super.didUpdateWidget(oldWidget);
    _hints();
  }

  // a QueryController shows the hint of the field whose name was just typed.
  void _hints() {
    final ctrl = _ctrl;
    if (ctrl is QueryController) ctrl.fields = widget.fields;
  }

  @override
  void dispose() {
    _ctrl.removeListener(_onText);
    if (widget.controller == null) _ctrl.dispose();
    _modeFocusNode.dispose();
    _searchFieldMarker.dispose();
    super.dispose();
  }

  void _replace(
    Context ctx,
    TextRange range,
    String contents, {
    ParserResult? completed,
  }) {
    if (_editing) return; // Prevent recursion
    try {
      _editing = true;
      setState(() {
        if (completed == null) return;
        switch (completed) {
          case ParserResultMode():
            _mode = completed;
            completed.apply(_parser);
            return;
          default:
            completed.apply(_parser);
            _filters.add(completed);
        }
      });

      ds.postframe(() {
        setState(() {
          _ctrl.value = _ctrl.value.replaced(range, contents);
        });
        ds.textediting.refocus(_ctrl);
      });
    } finally {
      _editing = false;
    }
  }

  void _onText() {
    if (_ctrl.text.isEmpty && _filters.isEmpty && _mode == ParserResult.close) {
      return setState(_resetParser);
    }

    setState(() {
      _parser.consume(_ctrl);
    });
  }

  void _editFilter(
    ParserResult filter,
    void Function(ParserResult) onChanged,
    VoidCallback closeChip,
  ) {
    var current = filter;
    setState(() {
      final _w = current.edit((upd) {
        setState(() {
          _filters = _filters.map<ParserResult>((e) => e == current ? upd : e).toList();
          current = upd;
        });
        onChanged(upd);
      });
      // Wrap in a plain Focus — NOT a FocusScope — purely to intercept the
      // Enter key. A FocusScope here would introduce a new focus-traversal
      // boundary nested inside Queryer's own FocusTraversalGroup, which traps
      // Tab/Shift+Tab: FocusTraversalPolicy.next()/previous() only searches
      // within the *nearest* enclosing scope, so Tab could never move past
      // this wrapper to reach sibling chips/fields. A plain Focus doesn't
      // create a scope boundary, so traversal continues normally.
      _updating = _w == null
          ? null
          : Focus(
              // the editors no longer take focus themselves, so Enter has somewhere to land.
              autofocus: true,
              onKeyEvent: (node, event) {
                if (event.logicalKey != LogicalKeyboardKey.enter) return KeyEventResult.ignored;
                if (event is! KeyDownEvent) return KeyEventResult.ignored;

                closeChip();
                return KeyEventResult.handled;
              },
              // Reinstates, closer to _w than our own onKeyEvent above, the
              // Enter/Space -> ActivateIntent binding Flutter otherwise only
              // registers once near the app root. Without this, a focused
              // control inside _w (a calendar chevron, a day cell, a year
              // selector) never gets to handle its own Enter press — our
              // onKeyEvent above is closer to it than that root-level
              // binding, so it always wins the race and closes the editor
              // instead. This lets _w's own focused control consume Enter
              // first when it has one.
              child: Shortcuts(
                shortcuts: const <ShortcutActivator, Intent>{
                  SingleActivator(LogicalKeyboardKey.enter): ActivateIntent(),
                  SingleActivator(LogicalKeyboardKey.numpadEnter): ActivateIntent(),
                  SingleActivator(LogicalKeyboardKey.space): ActivateIntent(),
                },
                child: _w,
              ),
            );
      // The chip itself keeps keyboard focus after being tapped (Material's
      // tap-to-focus), and autofocus only claims focus for a newly-attached
      // widget when nothing else in its scope already has it — so without
      // this, the field's own autofocus descendant (begin-date button,
      // calendar, etc.) would never actually take over. Clearing focus here
      // (not on a new node we own) lets that autofocus succeed on attach.
      if (_w != null) FocusManager.instance.primaryFocus?.unfocus();
    });
  }

  void _resetMode() {
    if (_mode == ParserResult.close) return;
    final current = _mode;
    setState(() => _mode = ParserResult.close);
    // Reset field to its default value and restore it in the parser's field list.
    current.reset(_parser);
    widget.onQuery(_ctrl.text);
  }

  void _refocusQuery() {
    widget.focusNode?.requestFocus();
    ds.textediting.refocus(_ctrl);
  }

  void _removeFilter(ParserResult filter) {
    setState(() {
      _filters.removeWhere((v) => v == filter);
    });

    // Reset field to its default value and restore it in the parser's field list.
    filter.reset(_parser);
    _refocusQuery();
  }

  bool _partialParse() {
    return !(_parser.current is Query);
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final chips = _filters.map((e) {
      return QueryerFilterChip(
        filter: e,
        onEdit: (filter, onChanged, closeChip) => _editFilter(filter, onChanged, closeChip),
        onRemove: () => _removeFilter(e),
      );
    }).toList();

    return ds.Shortcuts(
      enabled: defaults.desktop,
      bindings: {
        const SingleActivator(LogicalKeyboardKey.escape): (
          const Text('reset search'),
          () {
            print("queryer: escape");
            setState(_resetParser);
            return KeyEventResult.ignored;
          },
        ),
        const SingleActivator(LogicalKeyboardKey.arrowDown): (
          const Text('next suggestion'),
          () {
            // Only cycle suggestions while focus is on the search box —
            // once focus has moved into the suggestion list itself,
            // SuggestionList's own Focus.onKeyEvent handles it directly;
            // once it's moved into an open field editor (e.g. a calendar),
            // arrows should drive normal focus navigation there instead.
            if (!_searchFieldMarker.hasFocus || !(_suggestionKey.currentState?.hasItems ?? false)) {
              return KeyEventResult.ignored;
            }
            print("queryer: arrowDown");
            _suggestionKey.currentState?.cycle();
            return KeyEventResult.handled;
          },
        ),
        const SingleActivator(LogicalKeyboardKey.arrowUp): (
          const Text('previous suggestion'),
          () {
            if (!_searchFieldMarker.hasFocus || !(_suggestionKey.currentState?.hasItems ?? false)) {
              return KeyEventResult.ignored;
            }
            print("queryer: arrowUp");
            _suggestionKey.currentState?.cycle(-1);
            return KeyEventResult.handled;
          },
        ),
        const SingleActivator(LogicalKeyboardKey.enter): (
          const Text('select suggestion'),
          () {
            // Scoped to the search box itself, matching arrowDown/arrowUp
            // above — otherwise Enter would select a suggestion (e.g. the
            // first DateRange preset) even while focus is elsewhere, such as
            // inside an open field editor's own calendar/picker, which has
            // its own Enter handling for committing a manual selection.
            if (_searchFieldMarker.hasFocus && (_suggestionKey.currentState?.hasItems ?? false)) {
              print("queryer: enter -> select suggestion");
              _suggestionKey.currentState?.select();
              return KeyEventResult.handled;
            }
            if (_searchFieldMarker.hasFocus && _parser.accept()) return KeyEventResult.handled;
            print("queryer: enter -> no suggestion");
            return KeyEventResult.ignored;
          },
        ),
        const SingleActivator(LogicalKeyboardKey.tab): (
          const Text('accept value'),
          () => _searchFieldMarker.hasFocus && _parser.accept() ? KeyEventResult.handled : KeyEventResult.ignored,
        ),
        const SingleActivator(LogicalKeyboardKey.backspace): (
          const Text('highlight, then remove search mode'),
          () {
            if (_ctrl.text.isNotEmpty) return KeyEventResult.ignored;
            if (_mode == ParserResult.close) return KeyEventResult.ignored;
            if (!_modeFocusNode.hasFocus) {
              _modeFocusNode.requestFocus();
              return KeyEventResult.handled;
            }
            _resetMode();
            _refocusQuery();

            return KeyEventResult.handled;
          },
        ),
      },
      FocusTraversalGroup(
        policy: OrderedTraversalPolicy(),
        child: FocusTraversalOrder(
          order: const NumericFocusOrder(0),
          child: ds.Container(
            Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Container(
                  padding: widget.padding,
                  decoration: widget.decoration,
                  child: ds.CompactingMenu([
                    if (_mode != ParserResult.close)
                      ds.CompactingMenu.pinned(
                        GestureDetector(
                          onLongPress: _resetMode,
                          child: QueryerMode(mode: _mode, focus: _modeFocusNode),
                        ),
                      ),
                    ...widget.leading,
                    ds.CompactingMenu.expanded(
                      ds.Help(
                        Focus(
                          focusNode: _searchFieldMarker,
                          canRequestFocus: false,
                          skipTraversal: true,
                          child: TextField(
                            controller: _ctrl,
                            enabled: !widget.disabled,
                            autofocus: widget.autofocus,
                            focusNode: widget.focusNode,
                            decoration: widget.input,
                            onSubmitted: (v) {
                              if (_partialParse()) return;
                              widget.onQuery(v);
                              widget.focusNode?.requestFocus();
                              ds.textediting.refocus(_ctrl);
                            },
                          ),
                        ),
                        widget.help,
                      ),
                    ),
                    ...widget.trailing.map(
                      (w) => ds.CompactingMenu.wrap(
                        w,
                        (c) => FocusTraversalOrder(
                          order: const NumericFocusOrder(1),
                          child: c,
                        ),
                      ),
                    ),
                  ]),
                ),
                // the suggestions and the field's input, under the search box.
                if ((_updating ?? _parser.current) != ds.Empty) TextFieldTapRegion(child: _updating ?? _parser.current),
                TextFieldTapRegion(
                  child: Container(
                    margin: const EdgeInsets.only(top: ds.Defaults.kMarginDouble),
                    child: Wrap(
                      spacing: defaults.spacing / 2,
                      runSpacing: defaults.spacing / 2,
                      children: chips,
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
