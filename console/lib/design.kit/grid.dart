import 'package:material_ui/material_ui.dart';
import 'package:fixnum/fixnum.dart' as fixnum;
import 'errors.dart' as errors;
import 'help.dart';
import 'theme.defaults.dart';
import 'screens.dart' as screens;

class Grid<T> extends StatelessWidget {
  static fixnum.Int64 int64(int n) => fixnum.Int64(n);

  final Widget Function(BuildContext context, T i) render;
  final List<T> children;
  final Widget empty;
  final Widget overlay;
  final List<Widget> leading;
  final List<Widget> trailing;
  final bool loading;
  final Widget cause;
  final double maxCrossAxisExtent;
  final double aspectRatio;
  final EdgeInsets padding;
  final ScrollPhysics? physics;
  final Widget help;
  final bool shrink;

  const Grid(
    this.render, {
    super.key,
    this.leading = const [],
    this.trailing = const [],
    this.children = const [],
    this.loading = false,
    this.shrink = true,
    this.cause = errors.Cause.zero,
    this.empty = const SizedBox(),
    this.overlay = const SizedBox(),
    this.maxCrossAxisExtent = 512,
    this.aspectRatio = 2 / 3,
    this.padding = EdgeInsets.zero,
    this.physics,
    this.help = HelpScope.None,
  });

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final defaults = Defaults.of(context);
        final grid = GridView.builder(
          shrinkWrap: shrink,
          reverse: defaults.isCompact,
          physics: const NeverScrollableScrollPhysics(),
          padding: padding,
          itemCount: this.children.length,
          gridDelegate: SliverGridDelegateWithMaxCrossAxisExtent(
            maxCrossAxisExtent: maxCrossAxisExtent,
            crossAxisSpacing: defaults.spacing / 2, // Spacing between columns
            mainAxisSpacing: defaults.spacing / 2, // Spacing between rows
            childAspectRatio: aspectRatio,
          ),
          itemBuilder: (ctx, index) {
            return this.render(ctx, this.children.elementAt(index));
          },
        );

        return Help(
          screens.loading.Guard(
            SingleChildScrollView(
              physics: physics ?? NeverScrollableScrollPhysics(),
              reverse: defaults.isCompact,
              child: ConstrainedBox(
                constraints: BoxConstraints(
                  minHeight: constraints.hasBoundedHeight ? constraints.maxHeight : 0,
                ),
                child: Column(
                  mainAxisSize: MainAxisSize.max,
                  verticalDirection: defaults.isCompact ? VerticalDirection.up : VerticalDirection.down,
                  children: [
                    ...leading,
                    screens.Overlay(
                      children.length == 0 ? empty : grid,
                      overlay: overlay,
                    ),
                    ...trailing,
                  ],
                ),
              ),
            ),
            loading: loading,
            cause: cause,
          ),
          help,
        );
      },
    );
  }
}
