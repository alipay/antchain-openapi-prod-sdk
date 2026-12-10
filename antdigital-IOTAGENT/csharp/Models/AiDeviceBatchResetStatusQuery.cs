// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    // 设备批次重置状态查询
    public class AiDeviceBatchResetStatusQuery : TeaModel {
        // 设备Id
        /// <summary>
        /// <b>Example:</b>
        /// <para>11223344556778899</para>
        /// </summary>
        [NameInMap("device_id")]
        [Validation(Required=true)]
        public string DeviceId { get; set; }

        // 重置id
        /// <summary>
        /// <b>Example:</b>
        /// <para>重置id</para>
        /// </summary>
        [NameInMap("reset_id")]
        [Validation(Required=true)]
        public string ResetId { get; set; }

    }

}
