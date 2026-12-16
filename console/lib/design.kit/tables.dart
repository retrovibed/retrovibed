import 'package:material_ui/material_ui.dart';
import 'package:fixnum/fixnum.dart' as fixnum;
import 'errors.dart' as errors;
import 'container.dart' as c;
import 'empty.dart';
import 'help.dart';
import 'lazy.visible.dart';
import 'theme.defaults.dart';
import 'inputs.dart';
import 'screens.dart' as screens;

class TableRow extends StatefulWidget {
  static const EdgeInsets kPadding = const EdgeInsets.all(Defaults.kPaddingDouble / 2);
  static const EdgeInsets kMargin = const EdgeInsets.symmetric(horizontal: Defaults.kMarginDouble);
  final List<Widget> children;
  final void Function()? onTap;
  final EdgeInsets padding;
  final EdgeInsets margin;
  final Widget expanded;
  final bool maintainState;
  final List<BoxShadow> tint;
  final bool autoexpand;
  // defaults to the theme's border, const Border() removes it.
  final Border? border;

  const TableRow(
    this.children, {
    super.key,
    this.onTap,
    this.padding = kPadding,
    this.margin = kMargin,
    this.expanded = Empty,
    this.maintainState = true,
    this.tint = const [],
    this.autoexpand = false,
    this.border,
  });

  factory TableRow.single(
    Widget child, {
    Key? key,
    void Function()? onTap,
    EdgeInsets padding = kPadding,
    EdgeInsets margin = kMargin,
    Widget expanded = Empty,
    bool maintainState = true,
    List<BoxShadow> tint = const [],
    bool autoexpand = false,
    Border? border,
  }) {
    return TableRow(
      [Expanded(child: child)],
      key: key,
      onTap: onTap,
      padding: padding,
      margin: margin,
      expanded: expanded,
      maintainState: maintainState,
      tint: tint,
      autoexpand: autoexpand,
      border: border,
    );
  }

  @override
  State<TableRow> createState() => _TableRowState();
}

class _TableRowState extends State<TableRow> {
  bool _expanded = false;

  void _toggle() {
    setState(() => _expanded = !_expanded);
  }

  @override
  void initState() {
    super.initState();
    _expanded = widget.autoexpand;
  }

  @override
  Widget build(BuildContext context) {
    final themex = Theme.of(context);
    final defaults = Defaults.of(context);
    final onTap = widget.onTap ?? (widget.expanded != Empty ? _toggle : null);
    final row = Material(
      // Ensure Material doesn't block underlying colors
      color: Colors.transparent,
      child: Container(
        margin: widget.margin,
        child: InkWell(
          onTap: onTap,
          hoverColor: onTap != null ? themex.hoverColor : Colors.transparent,
          mouseCursor: onTap != null ? SystemMouseCursors.click : null,
          borderRadius: defaults.borderRadius,
          child: Container(
            padding: widget.padding,
            decoration: BoxDecoration(
              boxShadow: widget.tint,
              border: widget.border ?? defaults.border,
              borderRadius: defaults.borderRadius,
            ),
            child: Row(
              mainAxisSize: MainAxisSize.max,
              spacing: defaults.spacing,
              children: widget.children,
            ),
          ),
        ),
      ),
    );

    return Column(
      mainAxisSize: MainAxisSize.min,
      verticalDirection: defaults.isCompact ? VerticalDirection.up : VerticalDirection.down,
      children: [
        row,
        LazyVisible(
          widget.expanded,
          visible: _expanded,
          maintainState: widget.maintainState,
        ),
      ],
    );
  }
}

class TableHeader extends StatelessWidget {
  final List<Widget> children;
  final void Function()? onTap;
  final EdgeInsets? padding;
  const TableHeader(
    this.children, {
    super.key,
    this.onTap = defaulttap,
    this.padding,
  });

  @override
  Widget build(BuildContext context) {
    final defaults = Defaults.of(context);
    return Container(
      padding: padding ?? defaults.padding,
      child: Row(
        mainAxisSize: MainAxisSize.min,
        spacing: defaults.spacing,
        children: children,
      ),
    );
  }
}

class Table<T> extends StatelessWidget {
  static fixnum.Int64 offset(int n) => fixnum.Int64(n);
  static Widget Function(List<T> i) expanded<T>(
    Widget Function(T i) render, {
    List<Widget> leading = const [],
    List<Widget> trailing = const [],
  }) {
    return (List<T> items) {
      return Builder(
        builder: (context) {
          final defaults = Defaults.of(context);
          final list = defaults.isCompact ? items.reversed.map(render).toList() : items.map(render).toList();
          return SingleChildScrollView(
            reverse: defaults.isCompact,
            child: Column(
              spacing: defaults.spacing / 4,
              mainAxisSize: MainAxisSize.max,
              children: [...leading, ...list, ...trailing],
            ),
          );
        },
      );
    };
  }

  static Widget Function(List<T> i) inline<T>(Widget Function(T i) render) {
    return (List<T> items) {
      return Builder(
        builder: (context) {
          final defaults = Defaults.of(context);
          final list = defaults.isCompact ? items.reversed.map(render).toList() : items.map(render).toList();
          return Column(
            spacing: defaults.spacing / 4,
            mainAxisSize: MainAxisSize.min,
            children: list,
          );
        },
      );
    };
  }

  final Widget Function(List<T> i) render;
  final List<T> children;
  final Widget empty;
  final Widget leading;
  final Widget trailing;
  final Widget overlay;
  final Widget help;
  final bool loading;
  final Widget cause;
  final EdgeInsets padding;
  final EdgeInsets margin;
  final BoxDecoration decoration;
  final MainAxisSize? mainAxisSize;
  final bool collapsable;

  const Table(
    this.render, {
    super.key,
    this.leading = const SizedBox(),
    this.trailing = const SizedBox(),
    this.empty = const SizedBox(),
    this.overlay = const SizedBox(),
    this.children = const [],
    this.loading = false,
    this.cause = errors.Error.zero,
    this.help = HelpScope.None,
    this.padding = EdgeInsets.zero,
    this.margin = EdgeInsets.zero,
    this.mainAxisSize,
    this.collapsable = false,
    this.decoration = const BoxDecoration(),
  });

  @override
  Widget build(BuildContext context) {
    final content = children.length == 0 ? empty : this.render(children);
    return Help(
      LayoutBuilder(
        builder: (context, constraints) {
          final theme = Theme.of(context);
          final defaults = Defaults.of(context);
          final compact = defaults.isCompact;
          final bounded = constraints.hasTightHeight || (!collapsable && constraints.hasBoundedHeight);
          final _decoration = decoration.copyWith(color: decoration.color ?? theme.colorScheme.surface);
          final wrapped = c.Container(
            decoration: _decoration,
            screens.Loading(
              screens.Overlay(content, overlay: overlay),
              loading: loading,
              cause: cause,
            ),
          );
          return c.Container(
            padding: padding,
            margin: margin,
            Column(
              mainAxisSize: mainAxisSize ?? (bounded ? MainAxisSize.max : MainAxisSize.min),
              verticalDirection: compact ? VerticalDirection.up : VerticalDirection.down,
              children: [
                leading,
                bounded ? Expanded(child: wrapped) : wrapped,
                trailing,
              ],
            ),
          );
        },
      ),
      help,
    );
  }
}
