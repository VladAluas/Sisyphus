WITH T AS
(SELECT
   lbr.BATCH_RUN_ID
	,llr.LAYER_RUN_ID
	,lmr.MODULE_ID
	,m.MODULE_CODE
	,lmr.MODULE_RUN_ID
	,lmr.STATUS
	,lbr.START_TIME
FROM dp_ctrl.LOG_BATCH_RUN       lbr
LEFT JOIN dp_ctrl.LOG_LAYER_RUN  llr ON llr.BATCH_RUN_ID = lbr.BATCH_RUN_ID
LEFT JOIN dp_ctrl.LOG_MODULE_RUN lmr ON lmr.BATCH_RUN_ID = lbr.BATCH_RUN_ID
LEFT JOIN dp_ctrl.BATCH            b ON b.BATCH_ID       = lbr.BATCH_ID
LEFT JOIN dp_ctrl.LAYER            l ON l.LAYER_ID       = llr.LAYER_ID
LEFT JOIN dp_ctrl.MODULE           m ON m.MODULE_ID      = lmr.MODULE_ID
WHERE 1 = 1
	AND b.BATCH_CODE = 'GAPMINDER_BATCH'
	AND (lbr.STATUS        = 'FAILED'
		OR llr.STATUS        = 'FAILED'
		OR lmr.STATUS        = 'FAILED'
		OR lbr.REPROCESS_RUN = 'Y'
		OR llr.REPROCESS_RUN = 'Y'
		OR lmr.REPROCESS_RUN = 'Y'
			)
ORDER BY lbr.START_TIME
)
SELECT * FROM T

