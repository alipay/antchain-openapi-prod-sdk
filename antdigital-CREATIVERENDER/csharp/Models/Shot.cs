// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    // 逐镜脚本
    public class Shot : TeaModel {
        [NameInMap("shot_number")]
        [Validation(Required=false)]
        public long? ShotNumber { get; set; }

        [NameInMap("media_id")]
        [Validation(Required=false)]
        public string MediaId { get; set; }

        [NameInMap("shot_detail")]
        [Validation(Required=false)]
        public string ShotDetail { get; set; }

        [NameInMap("clips")]
        [Validation(Required=false)]
        public List<ShotClip> Clips { get; set; }

    }

}
