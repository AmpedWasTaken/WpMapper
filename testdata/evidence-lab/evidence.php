<?php
/*
Plugin Name: Evidence Lab
Version: 1.4.0-rc.2
*/

add_action('wp_enqueue_scripts', static function () {
    wp_enqueue_script('evidence-lab', plugins_url('example.js', __FILE__), array(), '44', true);
    wp_enqueue_style('evidence-theme', get_stylesheet_uri(), array(), 'lab-build');
});
