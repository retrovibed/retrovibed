import 'package:material_ui/material_ui.dart';
import 'package:window_manager/window_manager.dart' show DragToMoveArea;

import 'package:retrovibed/navbar.dart' as navbar;
import 'package:retrovibed/remote.dart' as remote;
import 'package:retrovibed/settings.dart' as settings;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/library.dart' as medialib;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/modals.dart' as modals;
import 'package:retrovibed/community.dart' as community;

/// The app's tab-based navigation: movie/library, remote control, community,
/// and settings, each behind a [DefaultTabController]-driven [TabBar] and
/// [TabBarView]. Self-contained so it can be tested without the auth/media
/// playback/network gates that wrap it in main.dart.
class Routes extends StatelessWidget {
  const Routes({super.key});

  @override
  Widget build(BuildContext context) {
    return DefaultTabController(
      length: 4,
      child: ds.build((context) {
        final theme = Theme.of(context);
        final defaults = ds.Defaults.of(context);
        final compact = defaults.isCompact;
        final nochrome = ds.Full.nochrome(context);
        final tabbar = TabBar(
          dividerHeight: 0,
          tabs: [
            Tab(icon: Icon(Icons.movie)),
            Tab(icon: Icon(Icons.settings_remote)),
            Tab(icon: Icon(Icons.groups)),
            Tab(icon: Icon(Icons.settings)),
          ],
        );

        Widget tabs = DecoratedBox(
          decoration: BoxDecoration(
            border: Border(
              bottom: BorderSide(
                width: 1.0,
                color: Theme.of(context).dividerColor,
              ),
            ),
          ),
          child: DragToMoveArea(
            child: Row(
              children: [
                Expanded(
                  child: tabbar,
                ),
                navbar.Hamburger(),
              ],
            ),
          ),
        );
        final margin = ds.Defaults.kMargin;
        return modals.Node(
          Scaffold(
            appBar: (!compact && !nochrome)
                ? PreferredSize(
                    preferredSize: Size.fromHeight(kTextTabBarHeight),
                    child: tabs,
                  )
                : null,
            bottomNavigationBar: (compact && !nochrome) ? tabs : null,
            body: ds.errors.Boundary(
              ds.Container(
                decoration: BoxDecoration(color: theme.colorScheme.surface),
                TabBarView(
                  // disable scrolling so that people dont accidently scroll
                  // through the tabs
                  physics: const NeverScrollableScrollPhysics(),
                  children: [
                    modals.Node(
                      media.AutoHelp(
                        media.Playlist.wrap((ctx, s) {
                          return media.VideoScreen(
                            medialib.Home(
                              margin: margin,
                              key: ValueKey("library"),
                              focus: defaults.mobile ? null : s.searchfocus,
                              controller: s.controller,
                              highlighted: s.known.id,
                              search: s.search,
                            ),
                            s.player,
                            s.playerfocus,
                            s.overlay,
                          );
                        }),
                      ),
                    ),
                    ds.loading.Pending(
                      modals.Node(
                        media.Playlist.wrap((ctx, s) {
                          return remote.AutoConnect(search: s.search, margin: margin);
                        }),
                      ),
                    ),
                    modals.Node(community.AutoHelp(community.Management(margin: margin))),
                    modals.Node(
                      settings.AutoHelp(
                        settings.Display(margin: margin),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        );
      }),
    );
  }
}
