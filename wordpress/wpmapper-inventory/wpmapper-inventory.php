<?php
/*
Plugin Name: WpMapper Extended Inventory
Description: Includes must-use plugin and drop-in inventories in an administrator's WpMapper report.
Version: 1.0.0
*/

defined( 'ABSPATH' ) || exit;

add_filter( 'rest_prepare_user', static function ( $response, $user, $request ) {
    if ( 'GET' !== $request->get_method() || '/wp/v2/users/me' !== $request->get_route()
        || (int) $user->ID !== get_current_user_id()
        || ! in_array( 'wpmapper_plugin_inventory', wp_parse_list( $request->get_param( '_fields' ) ?? '' ), true )
        || ! current_user_can( is_multisite() ? 'manage_network_plugins' : 'manage_options' ) ) {
        return $response;
    }

    require_once ABSPATH . 'wp-admin/includes/plugin.php';
    $inventory = array();
    foreach ( array( 'must_use_plugins' => get_mu_plugins(), 'drop_ins' => get_dropins() ) as $group => $files ) {
        $inventory[ $group ] = array();
        foreach ( $files as $file => $metadata ) {
            $inventory[ $group ][] = array(
                'plugin'  => $file,
                'version' => $metadata['Version'] ?? '',
            );
        }
    }

    $data = $response->get_data();
    $data['wpmapper_plugin_inventory'] = $inventory;
    $response->set_data( $data );
    $response->header( 'Cache-Control', 'private, no-store' );
    return $response;
}, 10, 3 );
