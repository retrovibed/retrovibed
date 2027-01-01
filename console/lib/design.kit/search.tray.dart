import 'package:material_ui/material_ui.dart';
import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:retrovibed/lucene.dart' as lucene;
import 'empty.dart';
import 'flutterx.dart';
import 'help.dart';
import 'buttons.dart';
import 'compacting.menu.dart';
import 'theme.defaults.dart';

abstract class textediting {
  static void refocus(TextEditingController? controller) {
    if (controller == null) return;
    postframe(() {
      controller.selection = TextSelection.fromPosition(
        TextPosition(offset: controller.text.length),
      );
    });
  }
}

// Used to inline filters into the search tray.
class SearchFilters extends StatelessWidget {
  final List<Widget> _current;
  const SearchFilters(this._current, {super.key});

  @override
  Widget build(BuildContext context) {
    return Row(mainAxisSize: MainAxisSize.min, children: this._current);
  }
}

class SearchTray extends StatefulWidget {
  static const kDecoration = const BoxDecoration(border: Defaults.kBorder, borderRadius: Defaults.kBorderRadius);
  static const kMargin = const EdgeInsets.only(bottom: Defaults.kMarginDouble);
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
      borderSide: BorderSide(color: Defaults.kHighlight),
    ),
  );
  static fixnum.Int64 Zero = fixnum.Int64.ZERO;

  final List<Widget> leading;
  final List<Widget> trailing;
  final Widget tuning;
  final Widget help;
  final List<lucene.Field> filters;
  final Future<void> Function(String i) onSubmitted;
  final void Function(fixnum.Int64 i) next;
  final fixnum.Int64 current;
  final bool empty;
  final bool autofocus;
  final bool disabled;
  final bool autoscroll;
  final TextEditingController? controller;
  final FocusNode? focus;
  final InputDecoration input;
  final Decoration decoration;
  final EdgeInsets margin;
  // the most suggestions shown in the dropdown.
  final int maxSuggestions;
  const SearchTray({
    super.key,
    required this.onSubmitted,
    required this.next,
    required this.current,
    required this.empty,
    this.leading = const [],
    this.trailing = const [],
    this.autofocus = false,
    this.disabled = false,
    this.autoscroll = false,
    this.focus,
    this.input = kInput,
    this.filters = const [],
    this.tuning = Empty,
    this.help = HelpScope.None,
    this.margin = kMargin,
    this.decoration = kDecoration,
    this.controller,
    this.maxSuggestions = 8,
  });

  @override
  State<SearchTray> createState() => _SearchTrayState();
}

class _SearchTrayState extends State<SearchTray> {
  final TextEditingController _defaultController = lucene.QueryController();
  final FocusNode _focusNode = FocusNode();

  @override
  void initState() {
    super.initState();
    if (widget.autoscroll) {
      postframe(() {
        if (!mounted) return;
        context.findRenderObject()?.showOnScreen();
      });
    }
  }

  @override
  void dispose() {
    _defaultController.dispose();
    _focusNode.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final defaults = Defaults.of(context);

    final pagination = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        IconButton(
          visualDensity: VisualDensity.compact,
          constraints: BoxConstraints(),
          padding: EdgeInsets.zero,
          onPressed: widget.current == SearchTray.Zero ? null : () => widget.next(widget.current - 1),
          icon: const Icon(Icons.arrow_left, size: 20),
        ),
        IconButton(
          visualDensity: VisualDensity.compact,
          constraints: BoxConstraints(),
          padding: EdgeInsets.zero,
          onPressed: widget.empty ? null : () => widget.next(widget.current + 1),
          icon: const Icon(Icons.arrow_right, size: 20),
        ),
      ],
    );

    final decoration = widget.input.copyWith(
      suffixIcon: pagination,
      isDense: lucene.Queryer.kInput.isDense,
      contentPadding: lucene.Queryer.kInput.contentPadding,
    );

    final searchbutton = Help(
      buttons.Search(
        onPressed: () => widget.onSubmitted((widget.controller ?? _defaultController).text),
      ),
      Hint(Text("refresh the search results")),
    );
    final trailing = [
      ...widget.trailing,
      defaults.desktop ? CompactingMenu.pinned(searchbutton) : searchbutton,
      widget.tuning,
    ];

    // one size for the tray's buttons, plain and loading icon buttons otherwise differ.
    final buttonstyle = (IconButtonTheme.of(context).style ?? const ButtonStyle()).copyWith(
      iconSize: const WidgetStatePropertyAll(24),
      padding: const WidgetStatePropertyAll(EdgeInsets.all(6)),
      minimumSize: const WidgetStatePropertyAll(Size.zero),
      tapTargetSize: MaterialTapTargetSize.shrinkWrap,
    );

    return Container(
      margin: widget.margin,
      child: IconButtonTheme(
        data: IconButtonThemeData(style: buttonstyle),
        child: lucene.Queryer(
          (v) => widget.onSubmitted(v),
          widget.filters,
          decoration: widget.decoration,
          input: decoration,
          autofocus: widget.autofocus,
          disabled: widget.disabled,
          controller: widget.controller ?? _defaultController,
          focusNode: widget.focus ?? _focusNode,
          leading: widget.leading,
          trailing: trailing,
          help: widget.help,
          maxSuggestions: widget.maxSuggestions,
        ),
      ),
    );
  }
}
