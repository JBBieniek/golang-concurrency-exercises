# Concept to Lab Map

Use this when you want to study one concept across multiple labs.

## goroutine lifecycle

Implementation labs:
- [`002_waitgroup_fan_out_lifecycle`](../labs/002_waitgroup_fan_out_lifecycle)
- [`009_ticker_lifecycle_and_stop`](../labs/009_ticker_lifecycle_and_stop)
- [`032_single_goroutine_metrics_aggregator`](../labs/032_single_goroutine_metrics_aggregator)
- [`047_metrics_collector_goroutine`](../labs/047_metrics_collector_goroutine)
- [`085_prevent_goroutine_leak_when_consumer_stops`](../labs/085_prevent_goroutine_leak_when_consumer_stops)
- [`091_lifecycle_wait_for_launched_goroutines`](../labs/091_lifecycle_wait_for_launched_goroutines)

Debug/fix labs:
- [`001_waitgroup_add_inside_goroutine`](../debugging/001_waitgroup_add_inside_goroutine)
- [`007_multiple_goroutines_close_same_channel`](../debugging/007_multiple_goroutines_close_same_channel)
- [`026_first_result_pattern_leaks_loser_goroutines`](../debugging/026_first_result_pattern_leaks_loser_goroutines)
- [`029_waitgroup_add_inside_goroutine_variant_2`](../debugging/029_waitgroup_add_inside_goroutine_variant_2)
- [`035_multiple_goroutines_close_same_channel_variant_2`](../debugging/035_multiple_goroutines_close_same_channel_variant_2)
- [`054_first_result_pattern_leaks_loser_goroutines_variant_2`](../debugging/054_first_result_pattern_leaks_loser_goroutines_variant_2)
- [`057_waitgroup_add_inside_goroutine_variant_3`](../debugging/057_waitgroup_add_inside_goroutine_variant_3)
- [`063_multiple_goroutines_close_same_channel_variant_3`](../debugging/063_multiple_goroutines_close_same_channel_variant_3)
- [`082_first_result_pattern_leaks_loser_goroutines_variant_3`](../debugging/082_first_result_pattern_leaks_loser_goroutines_variant_3)
- [`085_waitgroup_add_inside_goroutine_variant_4`](../debugging/085_waitgroup_add_inside_goroutine_variant_4)
- [`091_multiple_goroutines_close_same_channel_variant_4`](../debugging/091_multiple_goroutines_close_same_channel_variant_4)

## channels / channel ownership / close

Implementation labs:
- [`001_done_channel_completion`](../labs/001_done_channel_completion)
- [`003_unbuffered_channel_rendezvous`](../labs/003_unbuffered_channel_rendezvous)
- [`004_buffered_channel_backpressure`](../labs/004_buffered_channel_backpressure)
- [`005_channel_ownership_and_close_discipline`](../labs/005_channel_ownership_and_close_discipline)
- [`008_disable_select_cases_with_nil_channels`](../labs/008_disable_select_cases_with_nil_channels)
- [`012_bounded_concurrency_with_channel_semaphore`](../labs/012_bounded_concurrency_with_channel_semaphore)
- [`046_async_logger_with_graceful_close`](../labs/046_async_logger_with_graceful_close)
- [`076_channel_owned_aggregation_map`](../labs/076_channel_owned_aggregation_map)
- [`081_timeout_waiting_for_channel_receive`](../labs/081_timeout_waiting_for_channel_receive)
- [`083_nil_channel_state_machine`](../labs/083_nil_channel_state_machine)
- [`090_producer_closes_consumers_range`](../labs/090_producer_closes_consumers_range)
- [`092_one_shot_broadcast_via_close`](../labs/092_one_shot_broadcast_via_close)

Debug/fix labs:
- [`004_range_over_channel_that_is_never_closed`](../debugging/004_range_over_channel_that_is_never_closed)
- [`005_send_on_closed_channel_panic`](../debugging/005_send_on_closed_channel_panic)
- [`006_receiver_closes_producer_owned_channel`](../debugging/006_receiver_closes_producer_owned_channel)
- [`007_multiple_goroutines_close_same_channel`](../debugging/007_multiple_goroutines_close_same_channel)
- [`014_nil_channel_blocks_forever`](../debugging/014_nil_channel_blocks_forever)
- [`017_results_channel_never_closed`](../debugging/017_results_channel_never_closed)
- [`018_results_channel_closed_too_early`](../debugging/018_results_channel_closed_too_early)
- [`027_using_len_channel_for_correctness`](../debugging/027_using_len_channel_for_correctness)
- [`032_range_over_channel_that_is_never_closed_variant_2`](../debugging/032_range_over_channel_that_is_never_closed_variant_2)
- [`033_send_on_closed_channel_panic_variant_2`](../debugging/033_send_on_closed_channel_panic_variant_2)
- [`034_receiver_closes_producer_owned_channel_variant_2`](../debugging/034_receiver_closes_producer_owned_channel_variant_2)
- [`035_multiple_goroutines_close_same_channel_variant_2`](../debugging/035_multiple_goroutines_close_same_channel_variant_2)
- [`042_nil_channel_blocks_forever_variant_2`](../debugging/042_nil_channel_blocks_forever_variant_2)
- [`045_results_channel_never_closed_variant_2`](../debugging/045_results_channel_never_closed_variant_2)
- [`046_results_channel_closed_too_early_variant_2`](../debugging/046_results_channel_closed_too_early_variant_2)
- [`055_using_len_channel_for_correctness_variant_2`](../debugging/055_using_len_channel_for_correctness_variant_2)
- [`060_range_over_channel_that_is_never_closed_variant_3`](../debugging/060_range_over_channel_that_is_never_closed_variant_3)
- [`061_send_on_closed_channel_panic_variant_3`](../debugging/061_send_on_closed_channel_panic_variant_3)
- [`062_receiver_closes_producer_owned_channel_variant_3`](../debugging/062_receiver_closes_producer_owned_channel_variant_3)
- [`063_multiple_goroutines_close_same_channel_variant_3`](../debugging/063_multiple_goroutines_close_same_channel_variant_3)
- [`070_nil_channel_blocks_forever_variant_3`](../debugging/070_nil_channel_blocks_forever_variant_3)
- [`073_results_channel_never_closed_variant_3`](../debugging/073_results_channel_never_closed_variant_3)
- [`074_results_channel_closed_too_early_variant_3`](../debugging/074_results_channel_closed_too_early_variant_3)
- [`083_using_len_channel_for_correctness_variant_3`](../debugging/083_using_len_channel_for_correctness_variant_3)
- [`088_range_over_channel_that_is_never_closed_variant_4`](../debugging/088_range_over_channel_that_is_never_closed_variant_4)
- [`089_send_on_closed_channel_panic_variant_4`](../debugging/089_send_on_closed_channel_panic_variant_4)
- [`090_receiver_closes_producer_owned_channel_variant_4`](../debugging/090_receiver_closes_producer_owned_channel_variant_4)
- [`091_multiple_goroutines_close_same_channel_variant_4`](../debugging/091_multiple_goroutines_close_same_channel_variant_4)
- [`098_nil_channel_blocks_forever_variant_4`](../debugging/098_nil_channel_blocks_forever_variant_4)

## unbuffered channels / handshake

Implementation labs:
- [`003_unbuffered_channel_rendezvous`](../labs/003_unbuffered_channel_rendezvous)
- [`089_handshake_synchronization`](../labs/089_handshake_synchronization)

Debug/fix labs:
- [`003_unbuffered_send_with_no_receiver`](../debugging/003_unbuffered_send_with_no_receiver)
- [`031_unbuffered_send_with_no_receiver_variant_2`](../debugging/031_unbuffered_send_with_no_receiver_variant_2)
- [`059_unbuffered_send_with_no_receiver_variant_3`](../debugging/059_unbuffered_send_with_no_receiver_variant_3)
- [`087_unbuffered_send_with_no_receiver_variant_4`](../debugging/087_unbuffered_send_with_no_receiver_variant_4)

## buffered channels / backpressure

Implementation labs:
- [`003_unbuffered_channel_rendezvous`](../labs/003_unbuffered_channel_rendezvous)
- [`004_buffered_channel_backpressure`](../labs/004_buffered_channel_backpressure)
- [`088_backpressure_experiment_with_slow_consumer`](../labs/088_backpressure_experiment_with_slow_consumer)

Debug/fix labs:
- [`003_unbuffered_send_with_no_receiver`](../debugging/003_unbuffered_send_with_no_receiver)
- [`031_unbuffered_send_with_no_receiver_variant_2`](../debugging/031_unbuffered_send_with_no_receiver_variant_2)
- [`059_unbuffered_send_with_no_receiver_variant_3`](../debugging/059_unbuffered_send_with_no_receiver_variant_3)
- [`087_unbuffered_send_with_no_receiver_variant_4`](../debugging/087_unbuffered_send_with_no_receiver_variant_4)

## select / default / try-send

Implementation labs:
- [`006_select_timeout_around_slow_work`](../labs/006_select_timeout_around_slow_work)
- [`007_non_blocking_select_with_default`](../labs/007_non_blocking_select_with_default)
- [`008_disable_select_cases_with_nil_channels`](../labs/008_disable_select_cases_with_nil_channels)
- [`082_try_send_try_receive_style_select`](../labs/082_try_send_try_receive_style_select)

Debug/fix labs:
- [`025_busy_loop_caused_by_select_default`](../debugging/025_busy_loop_caused_by_select_default)
- [`053_busy_loop_caused_by_select_default_variant_2`](../debugging/053_busy_loop_caused_by_select_default_variant_2)
- [`081_busy_loop_caused_by_select_default_variant_3`](../debugging/081_busy_loop_caused_by_select_default_variant_3)

## nil channels

Implementation labs:
- [`008_disable_select_cases_with_nil_channels`](../labs/008_disable_select_cases_with_nil_channels)
- [`083_nil_channel_state_machine`](../labs/083_nil_channel_state_machine)

Debug/fix labs:
- [`014_nil_channel_blocks_forever`](../debugging/014_nil_channel_blocks_forever)
- [`042_nil_channel_blocks_forever_variant_2`](../debugging/042_nil_channel_blocks_forever_variant_2)
- [`070_nil_channel_blocks_forever_variant_3`](../debugging/070_nil_channel_blocks_forever_variant_3)
- [`098_nil_channel_blocks_forever_variant_4`](../debugging/098_nil_channel_blocks_forever_variant_4)

## timeouts / timers / tickers

Implementation labs:
- [`006_select_timeout_around_slow_work`](../labs/006_select_timeout_around_slow_work)
- [`009_ticker_lifecycle_and_stop`](../labs/009_ticker_lifecycle_and_stop)
- [`013_simple_ticker_rate_limiter`](../labs/013_simple_ticker_rate_limiter)
- [`028_context_timeout_around_operation`](../labs/028_context_timeout_around_operation)
- [`031_batch_by_size_or_timeout`](../labs/031_batch_by_size_or_timeout)
- [`053_per_operation_timeout_budget`](../labs/053_per_operation_timeout_budget)
- [`081_timeout_waiting_for_channel_receive`](../labs/081_timeout_waiting_for_channel_receive)
- [`084_periodic_heartbeat_and_shutdown`](../labs/084_periodic_heartbeat_and_shutdown)

## WaitGroup

Implementation labs:
- [`002_waitgroup_fan_out_lifecycle`](../labs/002_waitgroup_fan_out_lifecycle)

Debug/fix labs:
- [`001_waitgroup_add_inside_goroutine`](../debugging/001_waitgroup_add_inside_goroutine)
- [`002_missing_waitgroup_done_on_early_return`](../debugging/002_missing_waitgroup_done_on_early_return)
- [`024_panic_path_skips_waitgroup_done`](../debugging/024_panic_path_skips_waitgroup_done)
- [`029_waitgroup_add_inside_goroutine_variant_2`](../debugging/029_waitgroup_add_inside_goroutine_variant_2)
- [`030_missing_waitgroup_done_on_early_return_variant_2`](../debugging/030_missing_waitgroup_done_on_early_return_variant_2)
- [`052_panic_path_skips_waitgroup_done_variant_2`](../debugging/052_panic_path_skips_waitgroup_done_variant_2)
- [`057_waitgroup_add_inside_goroutine_variant_3`](../debugging/057_waitgroup_add_inside_goroutine_variant_3)
- [`058_missing_waitgroup_done_on_early_return_variant_3`](../debugging/058_missing_waitgroup_done_on_early_return_variant_3)
- [`080_panic_path_skips_waitgroup_done_variant_3`](../debugging/080_panic_path_skips_waitgroup_done_variant_3)
- [`085_waitgroup_add_inside_goroutine_variant_4`](../debugging/085_waitgroup_add_inside_goroutine_variant_4)
- [`086_missing_waitgroup_done_on_early_return_variant_4`](../debugging/086_missing_waitgroup_done_on_early_return_variant_4)

## worker pools / bounded concurrency

Implementation labs:
- [`010_fixed_worker_pool`](../labs/010_fixed_worker_pool)
- [`011_worker_pool_preserving_input_order`](../labs/011_worker_pool_preserving_input_order)
- [`012_bounded_concurrency_with_channel_semaphore`](../labs/012_bounded_concurrency_with_channel_semaphore)
- [`029_fail_fast_worker_pool`](../labs/029_fail_fast_worker_pool)
- [`050_worker_pool_for_benchmark_jobs`](../labs/050_worker_pool_for_benchmark_jobs)
- [`054_semaphore_for_limiting_node_probes`](../labs/054_semaphore_for_limiting_node_probes)
- [`078_fleet_validation_worker_pool`](../labs/078_fleet_validation_worker_pool)

## ordered results

Implementation labs:
- [`011_worker_pool_preserving_input_order`](../labs/011_worker_pool_preserving_input_order)
- [`051_ordered_results_for_concurrent_api_calls`](../labs/051_ordered_results_for_concurrent_api_calls)
- [`077_topological_run_order`](../labs/077_topological_run_order)

Debug/fix labs:
- [`013_lock_order_inversion`](../debugging/013_lock_order_inversion)
- [`041_lock_order_inversion_variant_2`](../debugging/041_lock_order_inversion_variant_2)
- [`069_lock_order_inversion_variant_3`](../debugging/069_lock_order_inversion_variant_3)
- [`097_lock_order_inversion_variant_4`](../debugging/097_lock_order_inversion_variant_4)

## semaphores

Implementation labs:
- [`012_bounded_concurrency_with_channel_semaphore`](../labs/012_bounded_concurrency_with_channel_semaphore)
- [`038_custom_semaphore_type`](../labs/038_custom_semaphore_type)
- [`054_semaphore_for_limiting_node_probes`](../labs/054_semaphore_for_limiting_node_probes)
- [`067_acquire_release_concurrency_token`](../labs/067_acquire_release_concurrency_token)

Debug/fix labs:
- [`020_semaphore_token_leak`](../debugging/020_semaphore_token_leak)
- [`048_semaphore_token_leak_variant_2`](../debugging/048_semaphore_token_leak_variant_2)
- [`076_semaphore_token_leak_variant_3`](../debugging/076_semaphore_token_leak_variant_3)

## rate limiting / token bucket

Implementation labs:
- [`013_simple_ticker_rate_limiter`](../labs/013_simple_ticker_rate_limiter)
- [`014_token_bucket_rate_limiter`](../labs/014_token_bucket_rate_limiter)
- [`079_burst_friendly_rate_limiter`](../labs/079_burst_friendly_rate_limiter)
- [`080_steady_rate_limiter`](../labs/080_steady_rate_limiter)

## fan-in / fan-out / merge

Implementation labs:
- [`002_waitgroup_fan_out_lifecycle`](../labs/002_waitgroup_fan_out_lifecycle)
- [`015_fan_in_merge`](../labs/015_fan_in_merge)
- [`055_merge_worker_result_streams`](../labs/055_merge_worker_result_streams)

## pipelines / stages

Implementation labs:
- [`016_three_stage_pipeline`](../labs/016_three_stage_pipeline)
- [`017_pipeline_with_early_cancellation`](../labs/017_pipeline_with_early_cancellation)
- [`056_cancelable_telemetry_pipeline`](../labs/056_cancelable_telemetry_pipeline)
- [`087_cpu_style_transformation_pipeline`](../labs/087_cpu_style_transformation_pipeline)

## cancellation / context

Implementation labs:
- [`017_pipeline_with_early_cancellation`](../labs/017_pipeline_with_early_cancellation)
- [`019_or_done_wrapper_for_cancellation`](../labs/019_or_done_wrapper_for_cancellation)
- [`027_context_cancellation_loop`](../labs/027_context_cancellation_loop)
- [`028_context_timeout_around_operation`](../labs/028_context_timeout_around_operation)
- [`030_first_success_wins_and_cancels_the_rest`](../labs/030_first_success_wins_and_cancels_the_rest)
- [`052_cancel_all_checks_after_first_validation_error`](../labs/052_cancel_all_checks_after_first_validation_error)
- [`056_cancelable_telemetry_pipeline`](../labs/056_cancelable_telemetry_pipeline)

Debug/fix labs:
- [`015_forgotten_context_cancel`](../debugging/015_forgotten_context_cancel)
- [`016_worker_ignores_context_cancellation`](../debugging/016_worker_ignores_context_cancellation)
- [`019_blocking_send_ignores_cancellation`](../debugging/019_blocking_send_ignores_cancellation)
- [`043_forgotten_context_cancel_variant_2`](../debugging/043_forgotten_context_cancel_variant_2)
- [`044_worker_ignores_context_cancellation_variant_2`](../debugging/044_worker_ignores_context_cancellation_variant_2)
- [`047_blocking_send_ignores_cancellation_variant_2`](../debugging/047_blocking_send_ignores_cancellation_variant_2)
- [`071_forgotten_context_cancel_variant_3`](../debugging/071_forgotten_context_cancel_variant_3)
- [`072_worker_ignores_context_cancellation_variant_3`](../debugging/072_worker_ignores_context_cancellation_variant_3)
- [`075_blocking_send_ignores_cancellation_variant_3`](../debugging/075_blocking_send_ignores_cancellation_variant_3)
- [`099_forgotten_context_cancel_variant_4`](../debugging/099_forgotten_context_cancel_variant_4)
- [`100_worker_ignores_context_cancellation_variant_4`](../debugging/100_worker_ignores_context_cancellation_variant_4)

## fail-fast / first success

Implementation labs:
- [`029_fail_fast_worker_pool`](../labs/029_fail_fast_worker_pool)
- [`030_first_success_wins_and_cancels_the_rest`](../labs/030_first_success_wins_and_cancels_the_rest)
- [`052_cancel_all_checks_after_first_validation_error`](../labs/052_cancel_all_checks_after_first_validation_error)
- [`096_race_multiple_backends_use_first_response`](../labs/096_race_multiple_backends_use_first_response)

## batching / coalescing

Implementation labs:
- [`031_batch_by_size_or_timeout`](../labs/031_batch_by_size_or_timeout)
- [`057_batch_telemetry_events_by_time_or_count`](../labs/057_batch_telemetry_events_by_time_or_count)
- [`097_coalesce_small_writes_into_batches`](../labs/097_coalesce_small_writes_into_batches)

## aggregators / metrics / telemetry / health

Implementation labs:
- [`032_single_goroutine_metrics_aggregator`](../labs/032_single_goroutine_metrics_aggregator)
- [`047_metrics_collector_goroutine`](../labs/047_metrics_collector_goroutine)
- [`056_cancelable_telemetry_pipeline`](../labs/056_cancelable_telemetry_pipeline)
- [`057_batch_telemetry_events_by_time_or_count`](../labs/057_batch_telemetry_events_by_time_or_count)
- [`058_aggregate_health_events_by_key`](../labs/058_aggregate_health_events_by_key)
- [`070_concurrent_histogram_with_shards`](../labs/070_concurrent_histogram_with_shards)
- [`094_atomic_metrics_counter`](../labs/094_atomic_metrics_counter)

## actor / mailbox / channel-owned state

Implementation labs:
- [`033_actor_style_counter_mailbox`](../labs/033_actor_style_counter_mailbox)
- [`059_actor_owned_state_instead_of_mutex`](../labs/059_actor_owned_state_instead_of_mutex)
- [`075_non_blocking_ish_logger_mailbox`](../labs/075_non_blocking_ish_logger_mailbox)
- [`076_channel_owned_aggregation_map`](../labs/076_channel_owned_aggregation_map)

## Mutex / locks

Implementation labs:
- [`020_mutex_protected_counter`](../labs/020_mutex_protected_counter)
- [`021_rwmutex_read_heavy_cache`](../labs/021_rwmutex_read_heavy_cache)
- [`059_actor_owned_state_instead_of_mutex`](../labs/059_actor_owned_state_instead_of_mutex)
- [`060_lock_around_shared_resource_usage`](../labs/060_lock_around_shared_resource_usage)

Debug/fix labs:
- [`010_copied_mutex_by_value_receiver`](../debugging/010_copied_mutex_by_value_receiver)
- [`012_rwmutex_upgrade_deadlock`](../debugging/012_rwmutex_upgrade_deadlock)
- [`013_lock_order_inversion`](../debugging/013_lock_order_inversion)
- [`038_copied_mutex_by_value_receiver_variant_2`](../debugging/038_copied_mutex_by_value_receiver_variant_2)
- [`040_rwmutex_upgrade_deadlock_variant_2`](../debugging/040_rwmutex_upgrade_deadlock_variant_2)
- [`041_lock_order_inversion_variant_2`](../debugging/041_lock_order_inversion_variant_2)
- [`066_copied_mutex_by_value_receiver_variant_3`](../debugging/066_copied_mutex_by_value_receiver_variant_3)
- [`068_rwmutex_upgrade_deadlock_variant_3`](../debugging/068_rwmutex_upgrade_deadlock_variant_3)
- [`069_lock_order_inversion_variant_3`](../debugging/069_lock_order_inversion_variant_3)
- [`094_copied_mutex_by_value_receiver_variant_4`](../debugging/094_copied_mutex_by_value_receiver_variant_4)
- [`096_rwmutex_upgrade_deadlock_variant_4`](../debugging/096_rwmutex_upgrade_deadlock_variant_4)
- [`097_lock_order_inversion_variant_4`](../debugging/097_lock_order_inversion_variant_4)

## RWMutex

Implementation labs:
- [`021_rwmutex_read_heavy_cache`](../labs/021_rwmutex_read_heavy_cache)

Debug/fix labs:
- [`012_rwmutex_upgrade_deadlock`](../debugging/012_rwmutex_upgrade_deadlock)
- [`040_rwmutex_upgrade_deadlock_variant_2`](../debugging/040_rwmutex_upgrade_deadlock_variant_2)
- [`068_rwmutex_upgrade_deadlock_variant_3`](../debugging/068_rwmutex_upgrade_deadlock_variant_3)
- [`096_rwmutex_upgrade_deadlock_variant_4`](../debugging/096_rwmutex_upgrade_deadlock_variant_4)

## shared maps / sync.Map / sharding

Implementation labs:
- [`012_bounded_concurrency_with_channel_semaphore`](../labs/012_bounded_concurrency_with_channel_semaphore)
- [`021_rwmutex_read_heavy_cache`](../labs/021_rwmutex_read_heavy_cache)
- [`023_sync_map_basics`](../labs/023_sync_map_basics)
- [`038_custom_semaphore_type`](../labs/038_custom_semaphore_type)
- [`041_sharded_map_for_reduced_lock_contention`](../labs/041_sharded_map_for_reduced_lock_contention)
- [`054_semaphore_for_limiting_node_probes`](../labs/054_semaphore_for_limiting_node_probes)
- [`061_concurrent_config_cache`](../labs/061_concurrent_config_cache)
- [`062_concurrent_lookup_table_tradeoffs`](../labs/062_concurrent_lookup_table_tradeoffs)
- [`076_channel_owned_aggregation_map`](../labs/076_channel_owned_aggregation_map)
- [`095_sharded_metric_counter`](../labs/095_sharded_metric_counter)
- [`100_singleflight_cache_stampede_prevention`](../labs/100_singleflight_cache_stampede_prevention)

Debug/fix labs:
- [`009_concurrent_map_writes`](../debugging/009_concurrent_map_writes)
- [`020_semaphore_token_leak`](../debugging/020_semaphore_token_leak)
- [`037_concurrent_map_writes_variant_2`](../debugging/037_concurrent_map_writes_variant_2)
- [`048_semaphore_token_leak_variant_2`](../debugging/048_semaphore_token_leak_variant_2)
- [`065_concurrent_map_writes_variant_3`](../debugging/065_concurrent_map_writes_variant_3)
- [`076_semaphore_token_leak_variant_3`](../debugging/076_semaphore_token_leak_variant_3)
- [`093_concurrent_map_writes_variant_4`](../debugging/093_concurrent_map_writes_variant_4)

## atomics / CAS / lock-free

Implementation labs:
- [`008_disable_select_cases_with_nil_channels`](../labs/008_disable_select_cases_with_nil_channels)
- [`022_atomic_counter`](../labs/022_atomic_counter)
- [`042_lock_free_treiber_stack_with_atomic_pointer`](../labs/042_lock_free_treiber_stack_with_atomic_pointer)
- [`043_lock_free_michael_scott_style_queue`](../labs/043_lock_free_michael_scott_style_queue)
- [`068_broadcast_cluster_status_updates`](../labs/068_broadcast_cluster_status_updates)
- [`071_cas_stack_under_contention`](../labs/071_cas_stack_under_contention)
- [`072_cas_queue_under_contention`](../labs/072_cas_queue_under_contention)
- [`092_one_shot_broadcast_via_close`](../labs/092_one_shot_broadcast_via_close)
- [`094_atomic_metrics_counter`](../labs/094_atomic_metrics_counter)

Debug/fix labs:
- [`021_atomic_and_non_atomic_mixed_access`](../debugging/021_atomic_and_non_atomic_mixed_access)
- [`049_atomic_and_non_atomic_mixed_access_variant_2`](../debugging/049_atomic_and_non_atomic_mixed_access_variant_2)
- [`077_atomic_and_non_atomic_mixed_access_variant_3`](../debugging/077_atomic_and_non_atomic_mixed_access_variant_3)

## sync.Once

Implementation labs:
- [`024_sync_once_one_time_initialization`](../labs/024_sync_once_one_time_initialization)

Debug/fix labs:
- [`022_sync_once_and_panic_behavior`](../debugging/022_sync_once_and_panic_behavior)
- [`050_sync_once_and_panic_behavior_variant_2`](../debugging/050_sync_once_and_panic_behavior_variant_2)
- [`078_sync_once_and_panic_behavior_variant_3`](../debugging/078_sync_once_and_panic_behavior_variant_3)

## sync.Cond / condition variables

Implementation labs:
- [`025_sync_cond_blocking_queue`](../labs/025_sync_cond_blocking_queue)
- [`036_cyclic_barrier_with_cond`](../labs/036_cyclic_barrier_with_cond)
- [`037_blocking_queue_with_cond`](../labs/037_blocking_queue_with_cond)
- [`063_blocking_queue_with_condition_variable`](../labs/063_blocking_queue_with_condition_variable)

Debug/fix labs:
- [`023_sync_cond_wait_without_predicate_loop`](../debugging/023_sync_cond_wait_without_predicate_loop)
- [`051_sync_cond_wait_without_predicate_loop_variant_2`](../debugging/051_sync_cond_wait_without_predicate_loop_variant_2)
- [`079_sync_cond_wait_without_predicate_loop_variant_3`](../debugging/079_sync_cond_wait_without_predicate_loop_variant_3)

## sync.Pool / buffer pools

Implementation labs:
- [`026_sync_pool_reusable_buffers`](../labs/026_sync_pool_reusable_buffers)
- [`093_reusable_scratch_buffer_pool`](../labs/093_reusable_scratch_buffer_pool)

## Future / Promise / async result

Implementation labs:
- [`034_future_promise_abstraction`](../labs/034_future_promise_abstraction)
- [`064_async_result_object`](../labs/064_async_result_object)

## Countdown latch

Implementation labs:
- [`035_countdown_latch`](../labs/035_countdown_latch)
- [`065_wait_until_n_services_are_ready`](../labs/065_wait_until_n_services_are_ready)

## Cyclic barrier / phase barrier

Implementation labs:
- [`036_cyclic_barrier_with_cond`](../labs/036_cyclic_barrier_with_cond)
- [`066_phase_barrier_for_repeated_rounds`](../labs/066_phase_barrier_for_repeated_rounds)

## Blocking queue

Implementation labs:
- [`025_sync_cond_blocking_queue`](../labs/025_sync_cond_blocking_queue)
- [`037_blocking_queue_with_cond`](../labs/037_blocking_queue_with_cond)
- [`063_blocking_queue_with_condition_variable`](../labs/063_blocking_queue_with_condition_variable)

## Pub/Sub / broadcast

Implementation labs:
- [`039_simple_pub_sub_bus`](../labs/039_simple_pub_sub_bus)
- [`068_broadcast_cluster_status_updates`](../labs/068_broadcast_cluster_status_updates)
- [`092_one_shot_broadcast_via_close`](../labs/092_one_shot_broadcast_via_close)

## priority queue / scheduling

Implementation labs:
- [`040_priority_queue_scheduler_skeleton`](../labs/040_priority_queue_scheduler_skeleton)
- [`048_simple_dependency_scheduler`](../labs/048_simple_dependency_scheduler)
- [`069_prioritized_test_scheduling`](../labs/069_prioritized_test_scheduling)

## dependency scheduler / topological order

Implementation labs:
- [`048_simple_dependency_scheduler`](../labs/048_simple_dependency_scheduler)
- [`077_topological_run_order`](../labs/077_topological_run_order)

## errgroup / task groups

Implementation labs:
- [`044_errgroup_like_task_group`](../labs/044_errgroup_like_task_group)
- [`073_task_group_with_first_error`](../labs/073_task_group_with_first_error)
- [`099_structured_task_group_from_primitives`](../labs/099_structured_task_group_from_primitives)

## singleflight / duplicate suppression / cache stampede

Implementation labs:
- [`045_singleflight_style_duplicate_suppression`](../labs/045_singleflight_style_duplicate_suppression)
- [`074_deduplicate_identical_expensive_calls`](../labs/074_deduplicate_identical_expensive_calls)
- [`086_duplicate_result_stream_to_log_and_consumer`](../labs/086_duplicate_result_stream_to_log_and_consumer)
- [`100_singleflight_cache_stampede_prevention`](../labs/100_singleflight_cache_stampede_prevention)

## async logging

Implementation labs:
- [`046_async_logger_with_graceful_close`](../labs/046_async_logger_with_graceful_close)
- [`075_non_blocking_ish_logger_mailbox`](../labs/075_non_blocking_ish_logger_mailbox)

## fleet/node/GPU validation

Implementation labs:
- [`049_mini_node_validation_simulator`](../labs/049_mini_node_validation_simulator)
- [`052_cancel_all_checks_after_first_validation_error`](../labs/052_cancel_all_checks_after_first_validation_error)
- [`054_semaphore_for_limiting_node_probes`](../labs/054_semaphore_for_limiting_node_probes)
- [`078_fleet_validation_worker_pool`](../labs/078_fleet_validation_worker_pool)
- [`098_gpu_node_qualification_toy_platform`](../labs/098_gpu_node_qualification_toy_platform)

## goroutine leaks

Implementation labs:
- [`085_prevent_goroutine_leak_when_consumer_stops`](../labs/085_prevent_goroutine_leak_when_consumer_stops)

Debug/fix labs:
- [`020_semaphore_token_leak`](../debugging/020_semaphore_token_leak)
- [`026_first_result_pattern_leaks_loser_goroutines`](../debugging/026_first_result_pattern_leaks_loser_goroutines)
- [`048_semaphore_token_leak_variant_2`](../debugging/048_semaphore_token_leak_variant_2)
- [`054_first_result_pattern_leaks_loser_goroutines_variant_2`](../debugging/054_first_result_pattern_leaks_loser_goroutines_variant_2)
- [`076_semaphore_token_leak_variant_3`](../debugging/076_semaphore_token_leak_variant_3)
- [`082_first_result_pattern_leaks_loser_goroutines_variant_3`](../debugging/082_first_result_pattern_leaks_loser_goroutines_variant_3)

## data races / race detector

Implementation labs:
- [`046_async_logger_with_graceful_close`](../labs/046_async_logger_with_graceful_close)
- [`096_race_multiple_backends_use_first_response`](../labs/096_race_multiple_backends_use_first_response)

Debug/fix labs:
- [`008_data_race_on_counter`](../debugging/008_data_race_on_counter)
- [`028_shared_slice_append_race`](../debugging/028_shared_slice_append_race)
- [`036_data_race_on_counter_variant_2`](../debugging/036_data_race_on_counter_variant_2)
- [`056_shared_slice_append_race_variant_2`](../debugging/056_shared_slice_append_race_variant_2)
- [`064_data_race_on_counter_variant_3`](../debugging/064_data_race_on_counter_variant_3)
- [`084_shared_slice_append_race_variant_3`](../debugging/084_shared_slice_append_race_variant_3)
- [`092_data_race_on_counter_variant_4`](../debugging/092_data_race_on_counter_variant_4)

## deadlocks / blocked forever

Debug/fix labs:
- [`003_unbuffered_send_with_no_receiver`](../debugging/003_unbuffered_send_with_no_receiver)
- [`004_range_over_channel_that_is_never_closed`](../debugging/004_range_over_channel_that_is_never_closed)
- [`012_rwmutex_upgrade_deadlock`](../debugging/012_rwmutex_upgrade_deadlock)
- [`014_nil_channel_blocks_forever`](../debugging/014_nil_channel_blocks_forever)
- [`017_results_channel_never_closed`](../debugging/017_results_channel_never_closed)
- [`031_unbuffered_send_with_no_receiver_variant_2`](../debugging/031_unbuffered_send_with_no_receiver_variant_2)
- [`032_range_over_channel_that_is_never_closed_variant_2`](../debugging/032_range_over_channel_that_is_never_closed_variant_2)
- [`040_rwmutex_upgrade_deadlock_variant_2`](../debugging/040_rwmutex_upgrade_deadlock_variant_2)
- [`042_nil_channel_blocks_forever_variant_2`](../debugging/042_nil_channel_blocks_forever_variant_2)
- [`045_results_channel_never_closed_variant_2`](../debugging/045_results_channel_never_closed_variant_2)
- [`059_unbuffered_send_with_no_receiver_variant_3`](../debugging/059_unbuffered_send_with_no_receiver_variant_3)
- [`060_range_over_channel_that_is_never_closed_variant_3`](../debugging/060_range_over_channel_that_is_never_closed_variant_3)
- [`068_rwmutex_upgrade_deadlock_variant_3`](../debugging/068_rwmutex_upgrade_deadlock_variant_3)
- [`070_nil_channel_blocks_forever_variant_3`](../debugging/070_nil_channel_blocks_forever_variant_3)
- [`073_results_channel_never_closed_variant_3`](../debugging/073_results_channel_never_closed_variant_3)
- [`087_unbuffered_send_with_no_receiver_variant_4`](../debugging/087_unbuffered_send_with_no_receiver_variant_4)
- [`088_range_over_channel_that_is_never_closed_variant_4`](../debugging/088_range_over_channel_that_is_never_closed_variant_4)
- [`096_rwmutex_upgrade_deadlock_variant_4`](../debugging/096_rwmutex_upgrade_deadlock_variant_4)
- [`098_nil_channel_blocks_forever_variant_4`](../debugging/098_nil_channel_blocks_forever_variant_4)

## send/close panics

Implementation labs:
- [`090_producer_closes_consumers_range`](../labs/090_producer_closes_consumers_range)

Debug/fix labs:
- [`005_send_on_closed_channel_panic`](../debugging/005_send_on_closed_channel_panic)
- [`006_receiver_closes_producer_owned_channel`](../debugging/006_receiver_closes_producer_owned_channel)
- [`007_multiple_goroutines_close_same_channel`](../debugging/007_multiple_goroutines_close_same_channel)
- [`018_results_channel_closed_too_early`](../debugging/018_results_channel_closed_too_early)
- [`033_send_on_closed_channel_panic_variant_2`](../debugging/033_send_on_closed_channel_panic_variant_2)
- [`034_receiver_closes_producer_owned_channel_variant_2`](../debugging/034_receiver_closes_producer_owned_channel_variant_2)
- [`035_multiple_goroutines_close_same_channel_variant_2`](../debugging/035_multiple_goroutines_close_same_channel_variant_2)
- [`046_results_channel_closed_too_early_variant_2`](../debugging/046_results_channel_closed_too_early_variant_2)
- [`061_send_on_closed_channel_panic_variant_3`](../debugging/061_send_on_closed_channel_panic_variant_3)
- [`062_receiver_closes_producer_owned_channel_variant_3`](../debugging/062_receiver_closes_producer_owned_channel_variant_3)
- [`063_multiple_goroutines_close_same_channel_variant_3`](../debugging/063_multiple_goroutines_close_same_channel_variant_3)
- [`074_results_channel_closed_too_early_variant_3`](../debugging/074_results_channel_closed_too_early_variant_3)
- [`089_send_on_closed_channel_panic_variant_4`](../debugging/089_send_on_closed_channel_panic_variant_4)
- [`090_receiver_closes_producer_owned_channel_variant_4`](../debugging/090_receiver_closes_producer_owned_channel_variant_4)
- [`091_multiple_goroutines_close_same_channel_variant_4`](../debugging/091_multiple_goroutines_close_same_channel_variant_4)

## semaphore bugs

Debug/fix labs:
- [`020_semaphore_token_leak`](../debugging/020_semaphore_token_leak)
- [`048_semaphore_token_leak_variant_2`](../debugging/048_semaphore_token_leak_variant_2)
- [`076_semaphore_token_leak_variant_3`](../debugging/076_semaphore_token_leak_variant_3)

## busy loops

Debug/fix labs:
- [`025_busy_loop_caused_by_select_default`](../debugging/025_busy_loop_caused_by_select_default)
- [`053_busy_loop_caused_by_select_default_variant_2`](../debugging/053_busy_loop_caused_by_select_default_variant_2)
- [`081_busy_loop_caused_by_select_default_variant_3`](../debugging/081_busy_loop_caused_by_select_default_variant_3)

## panic cleanup paths

Debug/fix labs:
- [`024_panic_path_skips_waitgroup_done`](../debugging/024_panic_path_skips_waitgroup_done)
- [`052_panic_path_skips_waitgroup_done_variant_2`](../debugging/052_panic_path_skips_waitgroup_done_variant_2)
- [`080_panic_path_skips_waitgroup_done_variant_3`](../debugging/080_panic_path_skips_waitgroup_done_variant_3)

## len(channel) trap

Debug/fix labs:
- [`027_using_len_channel_for_correctness`](../debugging/027_using_len_channel_for_correctness)
- [`055_using_len_channel_for_correctness_variant_2`](../debugging/055_using_len_channel_for_correctness_variant_2)
- [`083_using_len_channel_for_correctness_variant_3`](../debugging/083_using_len_channel_for_correctness_variant_3)
