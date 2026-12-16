import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/windowx.dart';
import 'identity.dart';

class Hamburger extends StatefulWidget {
  final WindowManagerX windowManager;
  Hamburger({super.key, WindowManagerX? windowManager}) : windowManager = windowManager ?? windowx;

  @override
  State<Hamburger> createState() => _HamburgerState();
}

class _HamburgerState extends State<Hamburger> {
  // the menu panel shrinks to its widest item, so every row carries this width.
  static const double _width = 168;

  bool _maximized = false;
  late final WindowEventsX _events = WindowEventsX(
    onMaximize: onWindowMaximize,
    onUnmaximize: onWindowUnmaximize,
  );

  @override
  void initState() {
    super.initState();
    widget.windowManager.addListener(_events);
    widget.windowManager.isMaximized().then((v) => setState(() => _maximized = v)).catchError((cause) {
      print("failed to read initial maximized state ${cause}");
    });
  }

  @override
  void dispose() {
    widget.windowManager.removeListener(_events);
    super.dispose();
  }

  void onWindowMaximize() {
    if (mounted) setState(() => _maximized = true);
  }

  void onWindowUnmaximize() {
    if (mounted) setState(() => _maximized = false);
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final surface = theme.colorScheme.surface;

    return Theme(
      data: theme.copyWith(
        menuButtonTheme: MenuButtonThemeData(
          style: ButtonStyle(
            // menu item buttons default to the arrow cursor on desktop.
            mouseCursor: WidgetStatePropertyAll(SystemMouseCursors.click),
            // the theme's hover, focus and press colors, which the login row resolves as well.
            overlayColor: WidgetStateProperty.resolveWith((states) {
              if (states.contains(WidgetState.pressed)) return theme.splashColor;
              if (states.contains(WidgetState.hovered)) return theme.hoverColor;
              if (states.contains(WidgetState.focused)) return theme.focusColor;
              return null;
            }),
            // desktop's compact density would shave the width and height off the minimum.
            visualDensity: VisualDensity.standard,
            minimumSize: WidgetStatePropertyAll(Size(_width, kMinInteractiveDimension)),
          ),
        ),
      ),
      child: MenuAnchor(
        // the menu starts at the button's right edge, so it needs its own width to sit inside it, and the extra is the gap from the edge.
        alignmentOffset: const Offset(-(_width + 2), 0),
        style: MenuStyle(
          alignment: AlignmentDirectional.bottomEnd,
          // the rows are full width, so the panel has no padding of its own.
          padding: WidgetStatePropertyAll(EdgeInsets.zero),
          backgroundColor: WidgetStatePropertyAll(surface),
          surfaceTintColor: WidgetStatePropertyAll(surface),
          elevation: WidgetStatePropertyAll(12),
          shadowColor: WidgetStatePropertyAll(Colors.black),
          shape: WidgetStatePropertyAll(
            RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(4),
              side: BorderSide(color: theme.colorScheme.outlineVariant),
            ),
          ),
        ),
        menuChildren: [
          // a hovered item takes focus, and an item losing focus closes the menu's child menus, which is the login entry's.
          MenuItemButton(
            requestFocusOnHover: false,
            leadingIcon: Icon(_maximized ? Icons.fullscreen_exit : Icons.fullscreen),
            onPressed: () => _maximized ? widget.windowManager.unmaximize() : widget.windowManager.maximize(),
            child: Text(_maximized ? "Minimize" : "Maximize"),
          ),
          MenuItemButton(
            requestFocusOnHover: false,
            leadingIcon: Icon(Icons.help),
            onPressed: () => ds.HelpScope.of(context)?.toggle(),
            child: Tooltip(message: "shortcut (alt+?)", child: Text("help")),
          ),
          SizedBox(
            width: _width,
            child: Identity(context, onExit: widget.windowManager.close),
          ),
        ],
        builder: (context, controller, _) => IconButton(
          tooltip: "menu",
          // the menu opens at the button's bottom edge, which should be the tab bar's, so the button is as tall as it.
          style: IconButton.styleFrom(
            minimumSize: Size.square(kTextTabBarHeight),
            visualDensity: VisualDensity.standard,
            shape: const RoundedRectangleBorder(borderRadius: BorderRadius.zero),
            foregroundColor: Colors.white,
          ),
          icon: const Icon(Icons.menu),
          onPressed: () => controller.isOpen ? controller.close() : controller.open(),
        ),
      ),
    );
  }
}
