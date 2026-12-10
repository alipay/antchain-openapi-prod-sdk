// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    // 设备重置结果
    public class AiDeviceResetResult : TeaModel {
        // 重置id
        /// <summary>
        /// <b>Example:</b>
        /// <para>11223344556778899</para>
        /// </summary>
        [NameInMap("reset_id")]
        [Validation(Required=true)]
        public string ResetId { get; set; }

        // 终态/受理状态：CLOUD_CLEARED / PENDING_PUSH / FAILED
        /// <summary>
        /// <b>Example:</b>
        /// <para>CLOUD_CLEARED</para>
        /// </summary>
        [NameInMap("status")]
        [Validation(Required=true)]
        public string Status { get; set; }

        // 设备id
        /// <summary>
        /// <b>Example:</b>
        /// <para>11223344556778899</para>
        /// </summary>
        [NameInMap("device_id")]
        [Validation(Required=true)]
        public string DeviceId { get; set; }

        // 处理信息描述
        /// <summary>
        /// <b>Example:</b>
        /// <para>处理信息描述</para>
        /// </summary>
        [NameInMap("message")]
        [Validation(Required=false)]
        public string Message { get; set; }

    }

}
