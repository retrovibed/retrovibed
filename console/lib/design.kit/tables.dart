import 'dart:async';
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
import 'stateful.dart';

class TableRow extends StatefulWidget {
  static const EdgeInsets kPadding = const EdgeInsets.symmetric(horizontal: Defaults.kPaddingDouble / 2);
  final List<Widget> children;
  final FutureOr<void> Function()? onTap;
  final EdgeInsets padding;
  final EdgeInsets margin;
  final Widget expanded;
  final bool maintainState;
  final List<BoxShadow> tint;
  final bool autoexpand;
  // defaults to the theme's border, const Border() removes it.
  final Border? border;
  // externally supplied error displayed on the row, takes effect when the row has no error of its own.
  final Widget cause;

  const TableRow(
    this.children, {
    super.key,
    this.cause = errors.Cause.zero,
    this.onTap,
    this.padding = kPadding,
    this.margin = EdgeInsets.zero,
    this.expanded = Empty,
    this.maintainState = true,
    this.tint = const [],
    this.autoexpand = false,
    this.border,
  });

  factory TableRow.single(
    Widget child, {
    Key? key,
    Widget cause = errors.Cause.zero,
    FutureOr<void> Function()? onTap,
    EdgeInsets padding = kPadding,
    EdgeInsets margin = EdgeInsets.zero,
    Widget expanded = Empty,
    bool maintainState = true,
    List<BoxShadow> tint = const [],
    bool autoexpand = false,
    Border? border,
  }) {
    return TableRow(
      [Expanded(child: child)],
      key: key,
      cause: cause,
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

class _TableRowState extends State<TableRow> with Stateful, LoadingState {
  bool _expanded = false;

  void _toggle() {
    setState(() => _expanded = !_expanded);
  }

  Future<void> _handleTap(FutureOr<void> Function() fn) {
    cause = errors.Cause.zero;
    return Future.sync(fn)
        .catchError((e) {
          setState(() => cause = e as errors.Cause);
        }, test: (e) => e is errors.Cause)
        .catchError((e, s) {
          setState(() => cause = errors.errors.cause.unknown(e, trace: s, onTap: () => this.cause = errors.Cause.zero));
        });
  }

  @override
  void initState() {
    super.initState();
    loading = false;
    _expanded = widget.autoexpand;
  }

  @override
  Widget build(BuildContext context) {
    final themex = Theme.of(context);
    final defaults = Defaults.of(context);
    final FutureOr<void> Function()? tap = widget.onTap ?? (widget.expanded != Empty ? _toggle : null);
    final VoidCallback? onTap = tap == null ? null : () => _handleTap(tap);

    return errors.errors.Boundary(
      Container(
        margin: widget.margin,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          verticalDirection: defaults.isCompact ? VerticalDirection.up : VerticalDirection.down,
          spacing: defaults.spacing / 4,
          children: [
            Material(
              // Ensure Material doesn't block underlying colors
              color: Colors.transparent,
              child: InkWell(
                onTap: onTap,
                hoverColor: onTap != null ? themex.hoverColor : Colors.transparent,
                mouseCursor: onTap != null ? SystemMouseCursors.click : null,
                borderRadius: defaults.borderRadius,
                child: Ink(
                  padding: widget.padding,
                  decoration: BoxDecoration(
                    color: themex.colorScheme.surface,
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
            LazyVisible(
              Container(
                decoration: BoxDecoration(
                  color: themex.colorScheme.surface,
                  boxShadow: widget.tint,
                  border: widget.border ?? defaults.border,
                  borderRadius: defaults.borderRadius,
                ),
                child: widget.expanded,
              ),
              visible: _expanded,
              maintainState: widget.maintainState,
            ),
          ],
        ),
      ),
      cause: cause != errors.Cause.zero ? cause : widget.cause,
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
    this.cause = errors.Cause.zero,
    this.help = HelpScope.None,
    this.padding = EdgeInsets.zero,
    this.margin = EdgeInsets.zero,
    this.mainAxisSize,
    this.collapsable = false,
    this.decoration = const BoxDecoration(),
  });

  @override
  Widget build(BuildContext context) {
    return Help(
      LayoutBuilder(
        builder: (context, constraints) {
          final defaults = Defaults.of(context);
          final compact = defaults.isCompact;
          final bounded = constraints.hasTightHeight || (!collapsable && constraints.hasBoundedHeight);
          final _decoration = decoration.copyWith(color: decoration.color ?? Colors.transparent);
          final content = c.Container(
            decoration: _decoration,
            screens.loading.Guard(
              screens.Overlay(children.length == 0 ? empty : this.render(children), overlay: overlay),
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
                bounded ? Expanded(child: content) : content,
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
