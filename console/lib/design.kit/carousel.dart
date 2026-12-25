import 'package:flutter/gestures.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'theme.defaults.dart';
import 'screens/loading.dart';
import 'container.dart' as _c;
import 'errors.dart';
import 'icon.dart' as ds;

class Carousel extends StatefulWidget {
  final EdgeInsets padding;
  final EdgeInsets margin;
  final BoxConstraints constraints;
  final Widget title;
  final Clip clip;
  final List<Widget> items;
  final bool loading;
  final Widget cause;
  final Widget background;
  final Widget empty;

  const Carousel({
    super.key,
    required this.title,
    required this.items,
    this.loading = false,
    this.cause = Cause.zero,
    this.padding = EdgeInsets.zero,
    this.margin = EdgeInsets.zero,
    this.background = const SizedBox(),
    this.empty = const SizedBox(),
    this.constraints = const BoxConstraints(),
    this.clip = Clip.antiAlias,
  });

  @override
  State<Carousel> createState() => _CarouselState();
}

class _CarouselState extends State<Carousel> {
  final _scroll = ScrollController();
  final _focus = FocusNode(debugLabel: 'ds.carousel');

  @override
  void dispose() {
    _scroll.dispose();
    _focus.dispose();
    super.dispose();
  }

  void _scrollBy(double delta) {
    if (!_scroll.hasClients) return;
    final pos = _scroll.position;
    _scroll.jumpTo((pos.pixels + delta).clamp(pos.minScrollExtent, pos.maxScrollExtent));
  }

  @override
  Widget build(BuildContext context) {
    const _scrollStep = 200.0;
    final defaults = Defaults.of(context);
    final titleIconSize = ds.Icon.autosize(context);
    return Focus(
      focusNode: _focus,
      onKeyEvent: (node, event) {
        if (!(event is KeyDownEvent || event is KeyRepeatEvent)) {
          return KeyEventResult.ignored;
        }

        // escape releases the carousel (highlight and vertical drag capture) without
        // closing whatever is behind it.
        if (event is KeyDownEvent && event.logicalKey == LogicalKeyboardKey.escape) {
          _focus.unfocus();
          return KeyEventResult.handled;
        }

        if (event.logicalKey != LogicalKeyboardKey.arrowRight && event.logicalKey != LogicalKeyboardKey.arrowLeft) {
          return KeyEventResult.ignored;
        }

        double delta = _scrollStep;
        if (event.logicalKey == LogicalKeyboardKey.arrowLeft) {
          delta = delta * -1.0;
        }

        _scrollBy(delta);
        return KeyEventResult.handled;
      },
      onFocusChange: (_) => setState(() {}),
      // TapRegion is pointer-down based and outside the gesture arena, so it fires
      // even when a card's InkWell wins the tap. the highlight reads hasFocus,
      // i.e. focus-within, so a child that already holds focus keeps it. ancestor
      // ds.Container text selections skip their click focus while focus is within
      // them, so they don't pull it back out.
      child: TapRegion(
        onTapInside: (_) {
          if (!_focus.hasFocus) _focus.requestFocus();
        },
        onTapOutside: (_) {
          if (_focus.hasFocus) _focus.unfocus();
        },
        child: _c.Container(
          constraints: widget.constraints,
          padding: widget.padding,
          margin: widget.margin,
          Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            spacing: defaults.spacing,
            children: [
              // every icon in the title is sized to the title's line height and buttons lose their padding,
              // so a title with buttons is no taller than a plain text title and the cards keep the same
              // size across carousels.
              IconTheme.merge(
                data: IconThemeData(size: titleIconSize),
                child: IconButtonTheme(
                  data: IconButtonThemeData(
                    style: ButtonStyle(
                      iconSize: WidgetStatePropertyAll(titleIconSize),
                      padding: const WidgetStatePropertyAll(EdgeInsets.zero),
                    ).merge(IconButtonTheme.of(context).style),
                  ),
                  child: widget.title,
                ),
              ),
              Expanded(
                child: _c.Container(
                  clipBehavior: widget.clip,
                  decoration: BoxDecoration(
                    color: Colors.transparent,
                    borderRadius: defaults.borderRadius,
                    boxShadow: _focus.hasFocus ? defaults.highlightTint : [],
                  ),
                  loading.Guard(
                    loading: widget.loading,
                    cause: widget.cause,
                    Stack(
                      children: [
                        if (widget.items.isEmpty) widget.background,
                        if (widget.items.isEmpty && !widget.loading) Center(child: widget.empty),
                        // while focused, a nested vertical drag recognizer beats the ancestor scroll
                        // view's, so the no-op claims vertical drags (touch, mouse and trackpad) that
                        // start inside the carousel and the page doesn't scroll. unfocused, vertical
                        // drags pass through to the page. the recognizer set is fixed at pointer-down,
                        // so the drag that focuses the carousel still scrolls the page. the Listener
                        // below sees raw pointer events, so horizontal scrolling is unaffected.
                        GestureDetector(
                          onVerticalDragUpdate: _focus.hasFocus ? (_) {} : null,
                          child: Listener(
                            onPointerSignal: (event) {
                              if (event is PointerScrollEvent) _scrollBy(event.scrollDelta.dx + event.scrollDelta.dy);
                            },
                            onPointerMove: (event) => _scrollBy(-event.delta.dx),
                            // two-finger trackpad swipes arrive as pan/zoom, not as moves or signals.
                            onPointerPanZoomUpdate: (event) => _scrollBy(-event.localPanDelta.dx),
                            child: SingleChildScrollView(
                              controller: _scroll,
                              scrollDirection: Axis.horizontal,
                              physics: const NeverScrollableScrollPhysics(),
                              child: Row(
                                mainAxisSize: MainAxisSize.min,
                                spacing: defaults.spacing,
                                children: widget.items,
                              ),
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
