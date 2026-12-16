import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/meta.dart' as meta;

class Themed extends StatelessWidget {
  static TextScaler autoscaling(BuildContext context) {
    return const TextScaler.linear(1.0);
  }

  final Widget child;

  const Themed(this.child, {super.key});

  @override
  Widget build(BuildContext context) {
    const stylebuttons = ButtonStyle(
      mouseCursor: WidgetStatePropertyAll<MouseCursor>(
        WidgetStateMouseCursor.clickable,
      ),
    );
    const clickCursor = WidgetStatePropertyAll<MouseCursor>(
      SystemMouseCursors.click,
    );

    final query = MediaQuery.of(context);
    final defaults = ds.Defaults.defaults;
    final defaultIconSize = ds.Icon.autosize(context);

    return authn.DevelopmentScope(
      meta.UploadScope(
        MediaQuery(
          data: query.copyWith(textScaler: Themed.autoscaling(context)),
          child: MaterialApp(
            debugShowCheckedModeBanner: false,
            darkTheme: ThemeData(
              brightness: Brightness.dark,
              hoverColor: defaults.highlight,
              extensions: [defaults.copyWith(isCompact: query.size.width < defaults.compact || defaults.mobile)],
              iconTheme: IconThemeData(size: defaultIconSize),
              iconButtonTheme: const IconButtonThemeData(style: stylebuttons),
              textButtonTheme: const TextButtonThemeData(style: stylebuttons),
              outlinedButtonTheme: const OutlinedButtonThemeData(style: stylebuttons),
              elevatedButtonTheme: const ElevatedButtonThemeData(style: stylebuttons),
              filledButtonTheme: const FilledButtonThemeData(style: stylebuttons),
              segmentedButtonTheme: const SegmentedButtonThemeData(style: stylebuttons),
              cardTheme: const CardThemeData(margin: EdgeInsets.all(10.0)),
              inputDecorationTheme: const InputDecorationTheme(
                focusColor: Colors.transparent,
              ),
              popupMenuTheme: const PopupMenuThemeData(mouseCursor: clickCursor),
              listTileTheme: const ListTileThemeData(mouseCursor: clickCursor),
              sliderTheme: SliderThemeData(
                overlayShape: SliderComponentShape.noOverlay,
              ),
            ),
            themeMode: ThemeMode.dark,
            home: Material(
              child: SafeArea(
                child: ds.MaterialLegacy(
                  ds.LoadingGuard(
                    ds.ErrorBoundary(
                      ds.HelpScope(child),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
